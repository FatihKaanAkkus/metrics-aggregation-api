package dedupe

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Service struct {
	client *redis.Client
}

func NewService(redisAddr string) *Service {
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	return &Service{client: rdb}
}

func (s *Service) CheckAndSet(ctx context.Context, eventID string, ttl time.Duration) (bool, error) {
	res, err := s.client.SetNX(ctx, eventID, true, ttl).Result()
	if err != nil {
		return false, err
	}
	return res, nil
}
