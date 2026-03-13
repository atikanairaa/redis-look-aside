package usecase

import (
	"fmt"
	"time"

	"redis-look-aside/domain"
)

type ProductUsecase struct {
	dbRepo    domain.ProductDBRepository
	cacheRepo domain.ProductCacheRepository
}

func NewProductUsecase(db domain.ProductDBRepository, cache domain.ProductCacheRepository) *ProductUsecase {
	return &ProductUsecase{
		dbRepo:    db,
		cacheRepo: cache,
	}
}

func (uc *ProductUsecase) GetProductDetail(productID string) (*domain.Product, error) {
	redisKey := "product_detail:" + productID

	// LANGKAH 1: Cek Cache (Redis) terlebih dahulu
	product, err := uc.cacheRepo.Get(redisKey)
	if err == nil && product != nil {
		// CACHE HIT! Data ketemu di Redis, langsung kembalikan (Sangat Cepat)
		fmt.Println("🚀[CACHE HIT] Data diambil dari Redis! Sangat cepat.")
		return product, nil
	}

	// LANGKAH 2: Jika gagal/tidak ada (CACHE MISS), ambil dari Database (Lambat)
	fmt.Println("❌ [CACHE MISS] Data tidak ada di Redis. Harus ambil ke Database...")
	product, err = uc.dbRepo.GetByID(productID)
	if err != nil {
		return nil, err
	}

	// LANGKAH 3: Simpan hasil dari Database ke Redis (agar pencarian berikutnya cepat)
	// Kita set kadaluarsa (TTL) selama 10 detik saja sebagai contoh
	err = uc.cacheRepo.Set(redisKey, product, 10*time.Second)
	if err != nil {
		fmt.Println("⚠️ [WARNING] Gagal menyimpan ke Redis:", err)
	} else {
		fmt.Println("💾 [CACHE SAVED] Data berhasil disimpan ke Redis untuk request berikutnya.")
	}

	// Kembalikan data ke user
	return product, nil
}