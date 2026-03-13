package redis

import (
	"context"
	"encoding/json"
	"time"

	"redis-look-aside/domain"
	"github.com/redis/go-redis/v9"
)

type productCacheRepository struct {
	client *redis.Client
}

func NewProductCacheRepository(client *redis.Client) domain.ProductCacheRepository {
	return &productCacheRepository{client: client}
}

func (c *productCacheRepository) Get(key string) (*domain.Product, error) {
	ctx := context.Background()
	
	// Ambil data dari Redis
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err // Akan error redis.Nil jika data tidak ada (Cache Miss)
	}

	// Ubah JSON string kembali menjadi struct Product
	var product domain.Product
	err = json.Unmarshal([]byte(val), &product)
	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (c *productCacheRepository) Set(key string, product *domain.Product, ttl time.Duration) error {
	ctx := context.Background()
	
	// Ubah Struct Product menjadi JSON string
	data, err := json.Marshal(product)
	if err != nil {
		return err
	}

	// Simpan ke Redis dengan waktu kadaluarsa (TTL)
	return c.client.Set(ctx, key, data, ttl).Err()
}