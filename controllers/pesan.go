package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"main/models"
)

// Menampilkan semua data pesan
func PesanTampil(c *gin.Context) {
	db := c.MustGet("db").(interface {
		Find(dest interface{}, conds ...interface{}) interface{}
	})

	var data []models.Pesan
	db.Find(&data)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"data":   data,
	})
}

// Menambah data pesan
func PesanTambah(c *gin.Context) {
	db := c.MustGet("db").(interface {
		Create(value interface{}) interface{}
	})

	var input models.Pesan

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": false,
			"pesan":  err.Error(),
		})
		return
	}

	db.Create(&input)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Data berhasil ditambahkan",
	})
}

// Mengubah data pesan
func PesanUbah(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Fitur ubah pesan belum diimplementasikan",
	})
}

// Menghapus data pesan
func PesanHapus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Fitur hapus pesan belum diimplementasikan",
	})
}