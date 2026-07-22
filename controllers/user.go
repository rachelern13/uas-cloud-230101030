package controllers

import (
	"crypto/sha1"
	"fmt"
	"net/http"

	jwtV3 "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main/models" // Sesuaikan dengan nama module di go.mod Anda
)

// --- STRUKTUR DATA (BINDING) ---

type StrukturUserTambah struct {
	Nama     string `json:"nama" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type StrukturUserUbah struct {
	Id       uint   `json:"id" binding:"required"`
	Nama     string `json:"nama" binding:"required"`
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type StrukturUserHapus struct {
	Id uint `json:"id" binding:"required"`
}

type StrukturLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// --- FUNGSI-FUNGSI CONTROLLER ---

// 1. Tampil Semua User
func UserTampil(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var modelUser []models.User
	db.Find(&modelUser)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Berhasil tampil data",
		"data":   modelUser,
	})
}

// 2. Tambah User (Dengan Enkripsi SHA1)
func UserTambah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var dataUser StrukturUserTambah

	if err := c.ShouldBindJSON(&dataUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "pesan": "Gagal membaca Data", "kesalahan": err.Error()})
		return
	}

	// Proses Enkripsi Password
	var sha = sha1.New()
	sha.Write([]byte(dataUser.Password))
	var encryptedString = fmt.Sprintf("%x", sha.Sum(nil))

	modelUser := models.User{
		Nama:     dataUser.Nama,
		Username: dataUser.Username,
		Password: encryptedString,
	}

	hasil := db.Create(&modelUser)
	if hasil.Error == nil {
		c.JSON(http.StatusOK, gin.H{"status": true, "pesan": "Berhasil tambah data", "data": modelUser})
	} else {
		c.JSON(http.StatusOK, gin.H{"status": false, "pesan": "Gagal tambah data", "kesalahan": hasil.Error.Error()})
	}
}

// 3. Ubah User (Dengan Enkripsi SHA1)
func UserUbah(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var dataUser StrukturUserUbah

	if err := c.ShouldBindJSON(&dataUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "pesan": "Gagal membaca Data", "kesalahan": err.Error()})
		return
	}

	var modelUser models.User
	cekUser := db.First(&modelUser, dataUser.Id)
	if cekUser.Error == nil {
		// Enkripsi Password Baru
		var sha = sha1.New()
		sha.Write([]byte(dataUser.Password))
		var encryptedString = fmt.Sprintf("%x", sha.Sum(nil))

		modelUser.Nama = dataUser.Nama
		modelUser.Username = dataUser.Username
		modelUser.Password = encryptedString

		db.Save(&modelUser)
		c.JSON(http.StatusOK, gin.H{"status": true, "pesan": "Berhasil ubah data", "data": modelUser})
	} else {
		c.JSON(http.StatusOK, gin.H{"status": false, "pesan": "Data tidak ditemukan"})
	}
}

// 4. Hapus User
func UserHapus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	var dataUser StrukturUserHapus

	if err := c.ShouldBindJSON(&dataUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "pesan": "Gagal membaca Data"})
		return
	}

	db.Delete(&models.User{}, dataUser.Id)
	c.JSON(http.StatusOK, gin.H{"status": true, "pesan": "Berhasil hapus data"})
}

// 5. Login Authenticator (Untuk JWT Middleware)
func UserLogin(c *gin.Context) (any, error) {
	db := c.MustGet("db").(*gorm.DB)
	var dataUser StrukturLogin

	if err := c.ShouldBindJSON(&dataUser); err != nil {
		return nil, jwtV3.ErrMissingLoginValues
	}

	// Enkripsi password input untuk dicocokkan
	var sha = sha1.New()
	sha.Write([]byte(dataUser.Password))
	var encryptedString = fmt.Sprintf("%x", sha.Sum(nil))

	var modelUser models.User
	cekUser := db.Where("username = ?", dataUser.Username).Where("password = ?", encryptedString).First(&modelUser)

	if cekUser.Error == nil {
		return modelUser, nil // Sukses
	}
	return nil, jwtV3.ErrFailedAuthentication // Gagal
}