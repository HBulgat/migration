package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/HBulgat/migration-server/admin"
	"github.com/HBulgat/migration-server/api"
	"github.com/HBulgat/migration-server/config"
	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/mcp"
	"github.com/HBulgat/migration-server/metrics"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	cfgPath := flag.String("config", "", "path to yaml config file")
	modeFlag := flag.String("mode", "", "run mode: all | admin | diff")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}
	if *modeFlag != "" {
		cfg.Server.Mode = *modeFlag
	}
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid configuration", "err", err)
		os.Exit(1)
	}

	var (
		rawCfgStore configstore.Store
		recStore    recordstore.Store
	)

	if cfg.MySQL.UseMemoryStore || cfg.MySQL.DSN == "" {
		slog.Warn("running with in-memory store (set MIGRATION_MYSQL_DSN for MySQL persistence)")
		rawCfgStore = configstore.NewMemoryStore()
		recStore = recordstore.NewMemoryStore()
	} else {
		db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
		if err != nil {
			slog.Error("failed to connect mysql", "err", err)
			os.Exit(1)
		}
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
			sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
		}
		rawCfgStore, err = configstore.NewMySQLStore(db)
		if err != nil {
			slog.Error("failed to init mysql configstore", "err", err)
			os.Exit(1)
		}
		recStore, err = recordstore.NewMySQLStore(db)
		if err != nil {
			slog.Error("failed to init mysql recordstore", "err", err)
			os.Exit(1)
		}
	}

	cfgStore := configstore.NewCachedStore(rawCfgStore, cfg.CacheTTL())

	engine, err := diff.NewEngine()
	if err != nil {
		slog.Error("failed to init diff engine", "err", err)
		os.Exit(1)
	}
	alertDispatcher := diff.NewAlertDispatcher(cfgStore, nil, cfg.Alert.MaxPerMinute, time.Minute)
	defer alertDispatcher.Close()

	diffSvc := diff.NewService(engine, cfgStore, recStore, alertDispatcher)
	diffSvc.SetNoDiffSampleRate(cfg.Diff.NoDiffSampleRate)

	cleanerCtx, cancelCleaner := context.WithCancel(context.Background())
	defer cancelCleaner()
	if cfg.MySQL.RecordRetention > 0 {
		go startRecordCleaner(cleanerCtx, recStore, cfg.MySQL.RecordRetention)
	}

	mode := cfg.Server.Mode
	serviceName := cfg.ServiceName()
	slog.SetDefault(slog.Default().With("service", serviceName, "mode", mode))
	metrics.ServiceInfo.WithLabelValues(serviceName, mode).Set(1)

	r := gin.New()
	r.Use(gin.Recovery(), middleware.SecurityHeaders(), func(c *gin.Context) {
		c.Header("X-Service-Name", serviceName)
		c.Next()
	})
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": serviceName, "mode": mode})
	})
	r.GET("/readyz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ready", "service": serviceName, "mode": mode})
	})
	r.GET("/metrics", middleware.BearerToken(cfg.Auth.InternalToken), metrics.Handler())

	tokenBlacklist := middleware.NewTokenBlacklist()
	if mode == "all" || mode == "admin" {
		admin.RegisterRoutes(r, admin.Deps{
			ConfigStore:    cfgStore,
			RecordStore:    recStore,
			DiffEngine:     engine,
			TokenBlacklist: tokenBlacklist,
			Auth: admin.AuthConfig{
				Username:      cfg.Auth.Username,
				Password:      cfg.Auth.Password,
				DisplayName:   cfg.Auth.DisplayName,
				JWTSecret:     cfg.Auth.JWTSecret,
				JWTExpiration: time.Duration(cfg.Auth.JWTExpirationHour) * time.Hour,
			},
		})
		mcp.RegisterRoutes(r, mcp.Deps{
			ConfigStore:    cfgStore,
			RecordStore:    recStore,
			DiffEngine:     engine,
			TokenBlacklist: tokenBlacklist,
			JWTSecret:      cfg.Auth.JWTSecret,
			InternalToken:  cfg.Auth.InternalToken,
			Version:        "2.0.0",
		})
	}

	apiDeps := api.Deps{InternalToken: cfg.Auth.InternalToken}
	if mode == "all" || mode == "admin" {
		apiDeps.ConfigStore = cfgStore
	}
	if mode == "all" || mode == "diff" {
		apiDeps.DiffService = diffSvc
	}
	api.RegisterRoutes(r, apiDeps)

	if cfg.Server.StaticDir != "" {
		registerSPAStatic(r, cfg.Server.StaticDir)
	}

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("service starting", "addr", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server listen failed", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("migration-server shutting down...")
	cancelCleaner()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func registerSPAStatic(r *gin.Engine, dir string) {
	indexPath := filepath.Join(dir, "index.html")
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/mcp") || p == "/healthz" || p == "/readyz" || p == "/metrics" {
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "not found"})
			return
		}
		clean := filepath.Clean(strings.TrimPrefix(p, "/"))
		candidate := filepath.Join(dir, clean)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			c.File(candidate)
			return
		}
		c.File(indexPath)
	})
}

func startRecordCleaner(ctx context.Context, store recordstore.Store, retentionDays int) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().AddDate(0, 0, -retentionDays)
			deleted, err := store.DeleteBefore(ctx, cutoff)
			if err != nil {
				slog.Warn("diff_record TTL cleanup failed", "err", err)
			} else if deleted > 0 {
				slog.Info("diff_record TTL cleanup removed expired rows", "deleted", deleted, "retention_days", retentionDays)
			}
		}
	}
}
