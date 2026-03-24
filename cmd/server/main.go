package main

import (
	"log"
	"net/http"
	"os"

	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/api"
	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/config"
	"github.com/joho/godotenv"
)

func main() {
	// Load HTTP server configuration
	cfg := loadConfig()

	// Ping services like Redis and ClickHouse to ensure connectivity
	if err := pingServices(cfg); err != nil {
		log.Fatal(err)
	}

	if err := initServices(cfg); err != nil {
		log.Fatal(err)
	}

	// Setup HTTP server
	mux := http.NewServeMux()

	// Register handlers
	mux.HandleFunc("POST /events", api.NewEventsHandler().PostEvents)
	mux.HandleFunc("GET /metrics", api.NewMetricsHandler(api.MetricsService).GetMetrics)
	mux.HandleFunc("GET /health", api.HealthHandler)

	// Start HTTP server
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	log.Printf("Starting server on http://localhost:%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

type SrvConfig struct {
	config.AppConfig
	Port string
}

func loadConfig() SrvConfig {
	// Load .env file if exists (for local development)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file present, for your information")
	}

	port := getEnv("PORT", "3333")

	redisAddr := getRequiredEnv("REDIS_ADDR")
	clickHouseAddr := getRequiredEnv("CLICKHOUSE_ADDR")
	clickHouseDB := getRequiredEnv("CLICKHOUSE_DB")
	clickHouseUser := getRequiredEnv("CLICKHOUSE_USER")
	clickHousePass := getRequiredEnv("CLICKHOUSE_PASS")

	return SrvConfig{
		Port: port,
		AppConfig: config.AppConfig{
			RedisAddr: redisAddr,
			ClickHouse: config.ClickHouseConfig{
				Addr: clickHouseAddr,
				DB:   clickHouseDB,
				User: clickHouseUser,
				Pass: clickHousePass,
			},
		},
	}
}

func getEnv(key, defaultVal string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultVal
}

func getRequiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Missing required environment variable: %s", key)
	}
	return value
}

func pingServices(cfg SrvConfig) error {
	// TODO: Implement actual ping logic for Redis and ClickHouse
	// For now, just log the configured addresses
	log.Printf("Pinging Redis at %s...", cfg.RedisAddr)
	log.Printf("Pinging ClickHouse at %s...", cfg.ClickHouse.Addr)
	return nil
}

func initServices(cfg SrvConfig) error {
	if err := api.InitDedupeService(cfg.RedisAddr); err != nil {
		return err
	}
	storageSvc, err := api.InitStorageService(cfg.ClickHouse.Addr, cfg.ClickHouse.DB, cfg.ClickHouse.User, cfg.ClickHouse.Pass)
	if err != nil {
		return err
	}
	if err := api.InitMetricsService(storageSvc.Conn(), "hourly_agg", "daily_agg"); err != nil {
		return err
	}
	return nil
}
