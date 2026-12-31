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
	"github.com/HBulgat/migration-server/alert"
	"github.com/HBulgat/migration-server/api"
	"github.com/HBulgat/migration-server/config"
	"github.com/HBulgat/migration-server/diff"
	"github.com/HBulgat/migration-server/mcp"
	"github.com/HBulgat/migration-server/metrics"
	"github.com/HBulgat/migration-server/middleware"
	"github.com/HBulgat/migration-server/service"
	"github.com/HBulgat/migration-server/store/configstore"
	"github.com/HBulgat/migration-server/store/recordstore"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// serverApp 封装按运行模式装配好的 HTTP 引擎与后台资源清理钩子。
type serverApp struct {
	Engine   *gin.Engine
	cleanups []func()
}

// Close 按逆序释放后台工作协程与清理器资源。
func (a *serverApp) Close() {
	for i := len(a.cleanups) - 1; i >= 0; i-- {
		a.cleanups[i]()
	}
}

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

	rawCfgStore, recStore := initStores(cfg)
	cfgStore := configstore.NewCachedStore(rawCfgStore, cfg.CacheTTL())

	app, err := buildApp(cfg, cfgStore, recStore)
	if err != nil {
		slog.Error("failed to build server app", "err", err)
		os.Exit(1)
	}
	defer app.Close()

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           app.Engine,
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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func initStores(cfg *config.Config) (configstore.Store, recordstore.Store) {
	if cfg.MySQL.UseMemoryStore || cfg.MySQL.DSN == "" {
		slog.Warn("running with in-memory store (set MIGRATION_MYSQL_DSN for MySQL persistence)")
		return configstore.NewMemoryStore(), recordstore.NewMemoryStore()
	}
	db, err := gorm.Open(mysql.Open(cfg.MySQL.DSN), &gorm.Config{})
	if err != nil {
		slog.Error("failed to connect mysql", "err", err)
		os.Exit(1)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(cfg.MySQL.MaxOpenConns)
		sqlDB.SetMaxIdleConns(cfg.MySQL.MaxIdleConns)
	}
	rawCfgStore, err := configstore.NewMySQLStore(db)
	if err != nil {
		slog.Error("failed to init mysql configstore", "err", err)
		os.Exit(1)
	}
	recStore, err := recordstore.NewMySQLStore(db)
	if err != nil {
		slog.Error("failed to init mysql recordstore", "err", err)
		os.Exit(1)
	}
	return rawCfgStore, recStore
}

// buildApp 按运行模式（all | admin | diff）显式装配路由、服务与后台任务。
func buildApp(cfg *config.Config, cfgStore configstore.Store, recStore recordstore.Store) (*serverApp, error) {
	mode := cfg.Server.Mode
	serviceName := cfg.ServiceName()
	slog.SetDefault(slog.Default().With("service", serviceName, "mode", mode))
	metrics.ServiceInfo.WithLabelValues(serviceName, mode).Set(1)

	engine, err := diff.NewEngine()
	if err != nil {
		return nil, err
	}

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

	app := &serverApp{Engine: r}

	if mode == "all" || mode == "admin" {
		mountAdmin(r, cfg, cfgStore, recStore, engine, serviceName)
	}
	if mode == "all" || mode == "diff" {
		mountDiff(r, app, cfg, cfgStore, recStore, engine)
	}

	if cfg.Server.StaticDir != "" {
		registerSPAStatic(r, cfg.Server.StaticDir)
	}
	return app, nil
}

func mountAdmin(r *gin.Engine, cfg *config.Config, cfgStore configstore.Store, recStore recordstore.Store, engine *diff.Engine, serviceName string) {
	tokenBlacklist := middleware.NewTokenBlacklist()
	admin.RegisterRoutes(r, admin.Deps{
		ConfigStore:            cfgStore,
		RecordStore:            recStore,
		CELValidator:           engine,
		TokenBlacklist:         tokenBlacklist,
		OpenAPIRateLimitPerMin: cfg.Server.OpenAPIRateLimitPerMin,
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
		CELValidator:   engine,
		TokenBlacklist: tokenBlacklist,
		JWTSecret:      cfg.Auth.JWTSecret,
		ServiceName:    serviceName,
		Version:        "2.0.0",
	})
	api.RegisterRoutes(r, api.Deps{
		ConfigStore:      cfgStore,
		InternalToken:    cfg.Auth.InternalToken,
		SDKTokenVerifier: service.NewSDKTokenService(cfgStore),
	})
}

func mountDiff(r *gin.Engine, app *serverApp, cfg *config.Config, cfgStore configstore.Store, recStore recordstore.Store, engine *diff.Engine) {
	alertDispatcher := alert.NewDispatcher(cfgStore, nil, cfg.Alert.MaxPerMinute, time.Minute)
	alertDispatcher.SetConsoleURL(cfg.Alert.ConsoleURL)
	app.cleanups = append(app.cleanups, alertDispatcher.Close)

	diffSvc := diff.NewService(engine, cfgStore, recStore, alertDispatcher)
	diffSvc.SetNoDiffSampleRate(cfg.Diff.NoDiffSampleRate)

	diff.RegisterRoutes(r, diff.RouterDeps{
		DiffService:      diffSvc,
		InternalToken:    cfg.Auth.InternalToken,
		SDKTokenVerifier: service.NewSDKTokenService(cfgStore),
	})

	if cfg.MySQL.RecordRetention > 0 {
		cleanerCtx, cancelCleaner := context.WithCancel(context.Background())
		app.cleanups = append(app.cleanups, cancelCleaner)
		go startRecordCleaner(cleanerCtx, recStore, cfg.MySQL.RecordRetention)
	}
}

func registerSPAStatic(r *gin.Engine, dir string) {
	indexPath := filepath.Join(dir, "index.html")
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/mcp") || p == "/healthz" || p == "/readyz" || p == "/metrics" || p == "/openapi.json" || p == "/openapi.yaml" {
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
