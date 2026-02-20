package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// 1. Ambil Kunci dari Brankas (.env)
	err := godotenv.Load()
	if err != nil {
		log.Println("Berjalan tanpa file .env (menggunakan variabel sistem)")
	}

	// 2. Siapkan Koneksi ke Kulkas (MongoDB)
	uri := os.Getenv("DB_URL")
	if uri == "" {
		uri = "mongodb://localhost:27017" // Alamat cadangan
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Println("Peringatan: Gagal konek ke Database, tapi server tetap jalan.")
	}
	defer client.Disconnect(ctx)

	// 3. Siapkan Pelayan Restoran (Gin Router)
	r := gin.Default()

	// 4. Menu Utama (Home)
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "Aktif",
			"pesan":  "Selamat datang di API Staffbase Clone!",
		})
	})

	// 5. Menu Pesan Soto (Contoh API Endpoint)
	r.GET("/pesan-soto", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"item":   "Soto Backend Go",
			"harga":  "Rp 25.000",
			"server": "Berjalan lancar",
		})
	})

	// 6. Jalankan Restoran
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	fmt.Println("Server siap di port " + port)
	r.Run(":" + port)
}