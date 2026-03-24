package api

import (
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/dedupe"
	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/metrics"
	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/storage"
)

var dedupeService *dedupe.Service
var storageService *storage.Service
var MetricsService *metrics.Service

func InitDedupeService(redisAddr string) error {
	dedupeService = dedupe.NewService(redisAddr)
	return nil
}

func InitStorageService(addr, db, user, pass string) (*storage.Service, error) {
	svc, err := storage.NewService(addr, db, user, pass)
	if err != nil {
		return nil, err
	}
	storageService = svc
	return svc, nil
}

func InitMetricsService(conn clickhouse.Conn, hourlyTable, dailyTable string) error {
	MetricsService = metrics.NewService(conn, hourlyTable, dailyTable)
	return nil
}
