package main

import (
	"context"
	"fmt"
	"time"

	"redis-look-aside/repository/mysql_mock"
	"redis-look-aside/repository/redis"
	"redis-look-aside/usecase"

	redisClient "github.com/redis/go-redis/v9"
)

func main() {
	// 1. Setup Koneksi Redis
	rdb := redisClient.NewClient(&redisClient.Options{
		Addr: "localhost:6379",
	})
	
	// Bersihkan cache lama untuk demo
	rdb.FlushDB(context.Background())

	// 2. Setup Dependency Injection (Clean Architecture)
	dbRepo := mysql_mock.NewProductDBRepository()
	cacheRepo := redis.NewProductCacheRepository(rdb)
	productUC := usecase.NewProductUsecase(dbRepo, cacheRepo)

	fmt.Println("=== DEMO IMPLEMENTASI LOOK-ASIDE CACHE ===")
	productID := "P001"

	// --- REQUEST PERTAMA (Pasti Cache Miss) ---
	fmt.Println("\n▶️ REQUEST 1: User pertama kali membuka halaman produk...")
	start1 := time.Now()
	product1, _ := productUC.GetProductDetail(productID)
	duration1 := time.Since(start1)
	fmt.Printf("📦 Hasil: %s - Rp%.0f\n", product1.Name, product1.Price)
	fmt.Printf("⏱️ Waktu eksekusi: %v\n", duration1)

	// --- REQUEST KEDUA (Pasti Cache Hit) ---
	fmt.Println("\n▶️ REQUEST 2: User lain membuka halaman produk yang sama detik berikutnya...")
	start2 := time.Now()
	product2, _ := productUC.GetProductDetail(productID)
	duration2 := time.Since(start2)
	fmt.Printf("📦 Hasil: %s - Rp%.0f\n", product2.Name, product2.Price)
	fmt.Printf("⏱️ Waktu eksekusi: %v\n", duration2)

	// --- REQUEST KETIGA (Setelah TTL Habis) ---
	fmt.Println("\n▶️ Menunggu 11 detik agar cache kadaluarsa (TTL habis)...")
	time.Sleep(11 * time.Second)

	fmt.Println("\n▶️ REQUEST 3: User membuka produk setelah 11 detik...")
	start3 := time.Now()
	product3, _ := productUC.GetProductDetail(productID)
	duration3 := time.Since(start3)
	fmt.Printf("📦 Hasil: %s - Rp%.0f\n", product3.Name, product3.Price)
	fmt.Printf("⏱️ Waktu eksekusi: %v\n", duration3)
}