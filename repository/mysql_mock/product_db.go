package mysql_mock

import (
	"errors"
	"fmt"
	"time"

	"redis-look-aside/domain"
)

type productDBRepository struct {
	// Di dunia nyata, ini berisi koneksi *sql.DB atau GORM
}

func NewProductDBRepository() domain.ProductDBRepository {
	return &productDBRepository{}
}

func (db *productDBRepository) GetByID(id string) (*domain.Product, error) {
	fmt.Println("⏳ [DATABASE] Menjalankan query ke MySQL/Postgres... (Sangat lambat)")
	
	// SIMULASI LAMBAT: Kita buat seolah-olah query database butuh waktu 2 detik
	time.Sleep(2 * time.Second)

	// Simulasi data di Database
	mockDatabase := map[string]domain.Product{
		"P001": {ID: "P001", Name: "Laptop Asus ROG", Price: 25000000, Stock: 10},
		"P002": {ID: "P002", Name: "Macbook Pro M3", Price: 35000000, Stock: 5},
	}

	product, exists := mockDatabase[id]
	if !exists {
		return nil, errors.New("produk tidak ditemukan di database")
	}

	return &product, nil
}