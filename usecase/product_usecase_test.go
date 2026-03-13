package usecase

import (
	"errors"
	"testing"
	"time"

	"redis-look-aside/domain"

	"github.com/stretchr/testify/assert"
)

// ==========================================
// 1. MANUAL MOCKS SETUP
// ==========================================

// Mock untuk Database (MySQL)
type mockProductDBRepo struct {
	getByIDFn func(id string) (*domain.Product, error)
}
func (m *mockProductDBRepo) GetByID(id string) (*domain.Product, error) {
	return m.getByIDFn(id)
}

// Mock untuk Cache (Redis)
type mockProductCacheRepo struct {
	getFn func(key string) (*domain.Product, error)
	setFn func(key string, product *domain.Product, ttl time.Duration) error
}
func (m *mockProductCacheRepo) Get(key string) (*domain.Product, error) {
	return m.getFn(key)
}
func (m *mockProductCacheRepo) Set(key string, product *domain.Product, ttl time.Duration) error {
	return m.setFn(key, product, ttl)
}


// ==========================================
// 2. TEST SCENARIOS
// ==========================================

func TestGetProductDetail_CacheHit(t *testing.T) {
	// Ekspektasi data
	expectedProduct := &domain.Product{ID: "P001", Name: "Laptop Test", Price: 10000}

	// Setup Mocks
	mockCache := &mockProductCacheRepo{
		getFn: func(key string) (*domain.Product, error) {
			// Simulasi data ketemu di Redis
			return expectedProduct, nil 
		},
	}
	mockDB := &mockProductDBRepo{
		getByIDFn: func(id string) (*domain.Product, error) {
			// Test akan GAGAL jika DB sampai dipanggil (karena harusnya ambil dari cache)
			t.Errorf("Database TIDAK BOLEH dipanggil saat Cache Hit!")
			return nil, nil
		},
	}

	uc := NewProductUsecase(mockDB, mockCache)
	result, err := uc.GetProductDetail("P001")

	// Validasi
	assert.NoError(t, err)
	assert.Equal(t, expectedProduct.Name, result.Name)
}

func TestGetProductDetail_CacheMiss_Then_DBSearch_Success(t *testing.T) {
	expectedProduct := &domain.Product{ID: "P001", Name: "Laptop Test", Price: 10000}
	isSavedToCache := false

	mockCache := &mockProductCacheRepo{
		getFn: func(key string) (*domain.Product, error) {
			// Simulasi data TIDAK ADA di Redis (Cache Miss)
			return nil, errors.New("redis: nil")
		},
		setFn: func(key string, product *domain.Product, ttl time.Duration) error {
			// Simulasi proses Save ke Redis setelah ambil dari DB
			isSavedToCache = true
			return nil
		},
	}
	mockDB := &mockProductDBRepo{
		getByIDFn: func(id string) (*domain.Product, error) {
			// Simulasi ngambil dari DB dan KETEMU
			return expectedProduct, nil
		},
	}

	uc := NewProductUsecase(mockDB, mockCache)
	result, err := uc.GetProductDetail("P001")

	// Validasi
	assert.NoError(t, err)
	assert.Equal(t, expectedProduct.Name, result.Name)
	assert.True(t, isSavedToCache, "Data HARUS disave ke cache setelah diambil dari DB")
}

func TestGetProductDetail_NotFound_Anywhere(t *testing.T) {
	mockCache := &mockProductCacheRepo{
		getFn: func(key string) (*domain.Product, error) {
			// Simulasi data TIDAK ADA di Redis
			return nil, errors.New("redis: nil")
		},
		setFn: func(key string, product *domain.Product, ttl time.Duration) error {
			return nil
		},
	}
	mockDB := &mockProductDBRepo{
		getByIDFn: func(id string) (*domain.Product, error) {
			// Simulasi data JUGA TIDAK ADA di DB
			return nil, errors.New("produk tidak ditemukan")
		},
	}

	uc := NewProductUsecase(mockDB, mockCache)
	result, err := uc.GetProductDetail("P999")

	// Validasi
	assert.Error(t, err)
	assert.EqualError(t, err, "produk tidak ditemukan")
	assert.Nil(t, result)
}