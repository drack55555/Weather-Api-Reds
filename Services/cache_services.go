package services

import (
	"context"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	rdb *redis.Client
}

func NewCacheService(redisAddr string) (*CacheService, error) {
	//create redis connection options, which tells how to connect to redis
	opts := &redis.Options{
		Addr:     redisAddr,
		Password: "",
		DB:       0, //default database
	}
	// client manages connection pool automatically
	redisClient := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	//Now ping the redis server to check availability
	if err := redisClient.Ping(ctx).Err(); err != nil {
		// If the ping fails (e.g., server is down or 5s timeout hit),
		// we log it and return the error. The app will fail to start.
		log.Printf("Failed to connect to Redis: %v", err)
		return nil, err
	}

	//if ping is successfull we create the final connection
	log.Println("Redis connnection successfull")
	return &CacheService{
		rdb: redisClient,
	}, nil
}

// Now define a gettter which will fetch value from Cache of ours
// we give context for timeout and cancellation
func (s *CacheService) GetCachedData(ctx context.Context, key string) (string, error) {

	val, err := s.rdb.Get(ctx, key).Result()

	if err != nil {
		return "", err
	}

	return val, nil
}

func (s *CacheService) SetForCache(ctx context.Context, key string, value string, expiration time.Duration) error {
	err := s.rdb.Set(ctx, key, value, expiration).Err()

	// 6b. Return the result.
	if err != nil {
		// If the set fails, we log it and return the error.
		log.Printf("Failed to set key in Redis: %v", err)
		return err
	}

	return nil
}
