package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Ambil kunci dari brankas .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Info: Berjalan tanpa file .env")
	}

	// 2. Siapkan pelayan restoran (Router)
	r := gin.Default()

	// 3. Buat pintu masuk "Home"
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"pesan": "Selamat datang di Restoran Backend Go!",
		})
	})

	// 4. Buat pintu masuk "Pesan Soto"
	r.GET("/pesan-soto", func(c *gin.Context) {
		urlDB := os.Getenv("DB_URL")
		c.JSON(http.StatusOK, gin.H{
			"menu":   "Soto Backend",
			"status": "Sedang dimasak",
			"info":   "Terhubung ke gudang: " + urlDB,
		})
	})

	// 5. Jalankan restoran di port yang ada di .env (default 8080)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Restoran buka di port:", port)
	r.Run(":" + port)
}