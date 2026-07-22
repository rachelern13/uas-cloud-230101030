package main

import (
	"log"
	"os"
	"time"

	jwtV3 "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"

	"main/ai"
	"main/controllers"
	"main/models"
	"main/services" 
	//"main/wa"       // Mengganti duplikasi ai menjadi wa
)

func main() {

	// Load environment variables
	err := godotenv.Load()
	if err != nil {
		log.Println("Gagal load .env, pakai default env")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8111"
	}

	// Inisialisasi Koneksi Database
	db := koneksi()

	// Auto Migrate Model
	db.AutoMigrate(&models.Informasi{})
	db.AutoMigrate(&models.User{})
	db.AutoMigrate(&models.Dokumen{})
	db.AutoMigrate(&models.Pesan{})

	r := gin.Default()

	// Middleware Default
	r.Use(cors.Default())
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// 1. Konfigurasi JWT Middleware
	key_jwt := os.Getenv("KEY_JWT")

	authMiddleware, err := jwtV3.New(&jwtV3.GinJWTMiddleware{
		Realm:       "fikom UDB",
		Key:         []byte(key_jwt),
		Timeout:     time.Hour,
		MaxRefresh:  time.Hour * 24,
		IdentityKey: "id",

		PayloadFunc: func(data any) jwt.MapClaims {
			value, ok := data.(models.User)

			if ok {
				return jwt.MapClaims{
					"id":   value.ID,
					"nama": value.Nama,
				}
			}

			return jwt.MapClaims{}
		},

		Authenticator: controllers.UserLogin,
	})

	if err != nil {
		log.Fatal("JWT Error:" + err.Error())
	}

	// Inisialisasi Middleware
	errInit := authMiddleware.MiddlewareInit()

	if errInit != nil {
		log.Fatal("authMiddleware.MiddlewareInit() Error:" + errInit.Error())
	}

	// =========================
	// ROUTE TANPA MIDDLEWARE
	// =========================

	r.POST("/login", authMiddleware.LoginHandler)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Server berjalan",
		})
	})

	// =========================
	// ROUTE SUHU TANPA LOGIN
	// =========================

	// POST suhu
	r.POST("/suhu", func(c *gin.Context) {

		var data map[string]interface{}

		if err := c.BindJSON(&data); err != nil {

			c.JSON(400, gin.H{
				"status": false,
				"pesan":  "JSON salah",
			})

			return
		}

		c.JSON(200, gin.H{
			"status": true,
			"data":   data,
		})
	})

	// GET suhu
	r.GET("/suhu", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"status": true,
			"pesan":  "Endpoint GET suhu aktif",
		})
	})

	// =========================
	// ROUTE GROUP JWT
	// =========================

	auth := r.Group("/backend")
	auth.Use(authMiddleware.MiddlewareFunc())

	{
		auth.GET("/", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": true,
				"pesan":  "Berhasil tampil area backend",
			})
		})

		// Route User
		auth.GET("/user", controllers.UserTampil)
		auth.POST("/user", controllers.UserTambah)
		auth.PUT("/user", controllers.UserUbah)
		auth.DELETE("/user", controllers.UserHapus)

		// Route Pesan
		auth.GET("/pesan", controllers.PesanTampil)
		auth.POST("/pesan", controllers.PesanTambah)
		auth.PUT("/pesan", controllers.PesanUbah)
		auth.DELETE("/pesan", controllers.PesanHapus)

		// Route Informasi
		auth.GET("/informasi", controllers.InformasiTampil)
		auth.POST("/informasi", controllers.InformasiTambah)
		auth.PUT("/informasi", controllers.InformasiUbah)
		auth.DELETE("/informasi", controllers.InformasiHapus)

		// METHOD DRIVE
		auth.POST("/drive", controllers.DriveUpload)
		auth.GET("/drive", controllers.DriveTampil)
		auth.GET("/drive/:id", controllers.DriveUnduh)
	}

	// ==========================================
	// PROSES INTEGRASI ENGINE (GIN, AI, & WA)
	// ==========================================

	// 1. Jalankan server Gin lewat background goroutine agar tidak memblokir kode di bawahnya
	go r.Run(":" + port)

	// 2. Inisialisasi Awal Engine Model AI
	ai.InitAi()

	// 3. Jalankan bot Telegram Pintar Mandiri yang baru
	services.StartSmartTelegramBot(db)

	// 4. Jalankan bot WhatsApp (Ini akan bertindak sebagai blocker utama agar aplikasi tetap standby)
	//wa.KonekWa(db)
	select {}
}