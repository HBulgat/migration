package main

import (
	"log"

	"github.com/HBulgat/migration-demo-go/config"
	"github.com/HBulgat/migration-demo-go/handler"
	"github.com/HBulgat/migration-demo-go/repository"
	"github.com/HBulgat/migration-demo-go/router"
	"github.com/HBulgat/migration-demo-go/service"
	migration "github.com/HBulgat/migration-sdk-go"
)

func main() {
	cfg := config.Load()

	client := migration.NewClient(&migration.Config{
		ConfigCenterClient: migration.ConfigCenterClientConfig{
			Enable:                      true,
			Address:                     cfg.ServerAddr,
			InternalToken:               cfg.InternalToken,
			TimeoutSeconds:              5,
			CacheEnable:                 true,
			CacheRefreshIntervalSeconds: 5,
		},
		DiffReporter: migration.DiffReporterConfig{
			Enable:         true,
			Address:        cfg.ServerAddr,
			InternalToken:  cfg.InternalToken,
			TimeoutSeconds: 5,
			QueueSize:      1024,
			WorkerCount:    4,
		},
		AsyncWaitTimeoutSeconds: 5,
	})
	defer client.Close()

	store := repository.NewSeedStore()
	h := handler.NewDemoHandler(
		client,
		service.NewOrderLegacyService(store),
		service.NewOrderV2Service(store),
		service.NewProfileService(store),
	)

	r := router.New(h)
	log.Printf("migration-demo-go listening on :%s (server=%s)", cfg.Port, cfg.ServerAddr)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
