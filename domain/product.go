package domain

import "time"

// Product adalah entitas utama kita
type Product struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// ProductDBRepository mensimulasikan database utama (MySQL/PostgreSQL) yang lambat
type ProductDBRepository interface {
	GetByID(id string) (*Product, error)
}

// ProductCacheRepository mensimulasikan cache (Redis) yang sangat cepat
type ProductCacheRepository interface {
	Get(key string) (*Product, error)
	Set(key string, product *Product, ttl time.Duration) error
}