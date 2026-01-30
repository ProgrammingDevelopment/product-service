package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 1. Definisikan Struct
type Product struct {
    ID    int     `json:"id"`
    Name  string  `json:"name"`
    Price float64 `json:"price"`
    Stock int     `json:"stock"`
}

// 2. Buat data dummy di memori (slice of products)
var products = []Product{
    {ID: 1, Name: "Laptop Gaming", Price: 15000000, Stock: 10},
    {ID: 2, Name: "Mouse Wireless", Price: 150000, Stock: 50},
    {ID: 3, Name: "Keyboard Mekanikal", Price: 750000, Stock: 20},
}

func main() {
    r := gin.Default()

    // Endpoint Check Health
    r.GET("/ping", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "UP"})
    })

    // 3. Endpoint baru: Mendapatkan semua produk
    r.GET("/products", func(c *gin.Context) {
        c.JSON(http.StatusOK, products)
    })

	// 4. Endpoint baru: Menambah produk baru (POST)
    r.POST("/products", func(c *gin.Context) {
        var newProduct Product

        // Mencoba membaca data JSON yang dikirim user
        // Jika format JSON salah, kembalikan error
        if err := c.ShouldBindJSON(&newProduct); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }

        // Jika sukses, masukkan ke slice 'products'
        products = append(products, newProduct)
        
        // Kembalikan data yang baru saja dibuat dengan status 201 (Created)
        c.JSON(http.StatusCreated, newProduct)
    })
    r.Run(":8080")
} 