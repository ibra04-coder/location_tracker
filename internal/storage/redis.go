package store

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"location_tracker/internal/config"
	"location_tracker/internal/model"

	"github.com/go-redis/redis/v8"
)

type RedisStore struct {
	client *redis.Client
	cfg    *config.Config
}

func NewRedisStore(cfg *config.Config) *RedisStore {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
		PoolSize: 100,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := client.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Не удалось подключиться к Redis: %v", err)
	}
	log.Println("Успешно подключено к Redis")

	return &RedisStore{
		client: client,
		cfg:    cfg,
	}
}

func (s *RedisStore) SaveLocation(ctx context.Context, loc *model.Location) error {
	locationKey := fmt.Sprintf("location:%s", loc.DeviceID)
	_, err := s.client.HSet(ctx, locationKey,
		"lat", loc.Latitude,
		"lon", loc.Longitude,
		"ts", loc.Timestamp,
	).Result()
	if err != nil {
		return fmt.Errorf("ошибка при записи последнего местоположения в Redis: %w", err)
	}

	go func() {
		historyKey := fmt.Sprintf("history:%s", loc.DeviceID)
		member := fmt.Sprintf("%f,%f", loc.Latitude, loc.Longitude)
		
		_, err := s.client.ZAdd(context.Background(), historyKey, &redis.Z{
			Score:  float64(loc.Timestamp),
			Member: member,
		}).Result()
		if err != nil {
			log.Printf("Ошибка при записи истории местоположений в Redis для %s: %v", loc.DeviceID, err)
			return
		}

		_, err = s.client.Expire(context.Background(), historyKey, s.cfg.HistoryTTL).Result()
		if err != nil {
			log.Printf("Ошибка при обновлении TTL для истории %s: %v", loc.DeviceID, err)
		}
	}()

	return nil
}

func (s *RedisStore) GetLastLocation(ctx context.Context, deviceID string) (*model.Location, error) {
	locationKey := fmt.Sprintf("location:%s", deviceID)
	data, err := s.client.HGetAll(ctx, locationKey).Result()
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении последнего местоположения из Redis: %w", err)
	}

	if len(data) == 0 {
		return nil, nil
	}

	lat, _ := strconv.ParseFloat(data["lat"], 64)
	lon, _ := strconv.ParseFloat(data["lon"], 64)
	ts, _ := strconv.ParseInt(data["ts"], 10, 64)

	return &model.Location{
		DeviceID:  deviceID,
		Latitude:  lat,
		Longitude: lon,
		Timestamp: ts,
	}, nil
}

func (s *RedisStore) GetLastLocationsBulk(ctx context.Context, deviceIDs []string) ([]*model.Location, error) {
	if len(deviceIDs) == 0 {
		return []*model.Location{}, nil
	}

	pipe := s.client.Pipeline()
	cmds := make([]*redis.StringStringMapCmd, len(deviceIDs))

	for i, deviceID := range deviceIDs {
		locationKey := fmt.Sprintf("location:%s", deviceID)
		cmds[i] = pipe.HGetAll(ctx, locationKey)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("ошибка при выполнении пакетного запроса к Redis: %w", err)
	}

	locations := make([]*model.Location, len(deviceIDs))
	for i, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil && err != redis.Nil {
			log.Printf("Ошибка при получении данных для deviceID %s из Redis: %v", deviceIDs[i], err)
			locations[i] = nil
			continue
		}

		if len(data) == 0 {
			locations[i] = nil
			continue
		}

		lat, _ := strconv.ParseFloat(data["lat"], 64)
		lon, _ := strconv.ParseFloat(data["lon"], 64)
		ts, _ := strconv.ParseInt(data["ts"], 10, 64)

		locations[i] = &model.Location{
			DeviceID:  deviceIDs[i],
			Latitude:  lat,
			Longitude: lon,
			Timestamp: ts,
		}
	}

	return locations, nil
}
