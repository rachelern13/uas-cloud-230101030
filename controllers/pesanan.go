package controllers

import (

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"main/models"
)

// ======================
// TAMBAH PESANAN
// ======================
func PesananTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input models.Pesanan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// hitung total awal
	total := input.Harga * float64(input.Jumlah)

	// aturan diskon
	if total > 50000 {
		input.Diskon = 0.1 * total
		input.TipePelanggan = "Gold"
	} else {
		input.Diskon = 0
		input.TipePelanggan = "Regular"
	}

	// total setelah diskon
	input.TotalHarga = total - input.Diskon

	db.Create(&input)
	c.JSON(200, input)
}

// ======================
// TAMPIL PESANAN
// ======================
func PesananTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var data []models.Pesanan
	db.Find(&data)

	c.JSON(200, data)
}