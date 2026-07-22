package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"main/models"
)

// ======================
// TAMPIL DATA
// ======================
func InformasiTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var data []models.Informasi
	db.Find(&data)

	c.JSON(http.StatusOK, data)
}

// ======================
// TAMBAH DATA
// ======================
func InformasiTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	var input models.Informasi
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	db.Create(&input)
	c.JSON(200, input)
}

// ======================
// UBAH DATA
// ======================
func InformasiUbah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	var data models.Informasi
	if err := db.First(&data, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "Data tidak ditemukan"})
		return
	}

	var input models.Informasi
	c.ShouldBindJSON(&input)

	data.Judul = input.Judul
	data.Konten = input.Konten
	data.UrlDokumen = input.UrlDokumen

	db.Save(&data)
	c.JSON(200, data)
}

// ======================
// HAPUS DATA
// ======================
func InformasiHapus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	id := c.Param("id")

	var data models.Informasi
	if err := db.First(&data, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "Data tidak ditemukan"})
		return
	}

	db.Delete(&data)
	c.JSON(200, gin.H{"message": "Data berhasil dihapus"})
}