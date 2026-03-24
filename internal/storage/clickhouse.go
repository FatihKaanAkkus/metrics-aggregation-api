package storage

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/FatihKaanAkkus/metrics-aggregation-api/internal/shared/interfaces"
)

type Service struct {
	conn       clickhouse.Conn
	eventQueue chan interfaces.Event // Buffered channel for async processing
}

func NewService(addr, db, user, pass string) (*Service, error) {
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{addr},
		Auth: clickhouse.Auth{
			Database: db,
			Username: user,
			Password: pass,
		},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, err
	}

	s := &Service{
		conn:       conn,
		eventQueue: make(chan interfaces.Event, 20000),
	}

	go s.runBatchInserter()

	return s, nil
}

func (s *Service) Conn() clickhouse.Conn {
	return s.conn
}

func (s *Service) Ping(ctx context.Context) error {
	return s.conn.Ping(ctx)
}

func (s *Service) EnqueueEvent(evt interfaces.Event) {
	s.eventQueue <- evt
}

func (s *Service) runBatchInserter() {
	// TODO: Make batch size and flush interval configurable
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	batchSize := 500
	buffer := make([]interfaces.Event, 0, batchSize)

	for {
		select {
		case evt := <-s.eventQueue:
			buffer = append(buffer, evt)
			if len(buffer) >= batchSize {
				s.flush(buffer)
				buffer = buffer[:0]
			}
		case <-ticker.C:
			if len(buffer) > 0 {
				s.flush(buffer)
				buffer = buffer[:0]
			}
		}
	}
}

func (s *Service) flush(events []interfaces.Event) {
	ctx := context.Background()
	batch, err := s.conn.PrepareBatch(ctx,
		"INSERT INTO events (event_name, channel, campaign_id, user_id, ts, tags, metadata) VALUES (?, ?, ?, ?, ?, ?, ?)")
	if err != nil {
		log.Printf("prepare batch failed: %v", err)
		return
	}

	for _, e := range events {
		ts := time.Unix(int64(e.Timestamp), 0).UTC()
		metaBytes, _ := json.Marshal(e.Metadata) // Optional as metadata can be empty

		if err := batch.Append(
			e.EventName,
			e.Channel,
			e.CampaignID,
			e.UserID,
			ts,
			e.Tags,
			string(metaBytes),
		); err != nil {
			log.Printf("append failed: %v", err)
		}
	}

	if err := batch.Send(); err != nil {
		log.Printf("send batch failed: %v", err)
	} else {
		log.Printf("flushed %d events", len(events))
	}
}
