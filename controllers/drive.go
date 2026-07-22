package controllers

import (
	"io/ioutil"
	"net/http"
	"encoding/base64"
	"encoding/json"
	"bytes"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"main/models"
)

func DriveUpload(c *gin.Context) {

	fileName := c.PostForm("fileName")

	file, _ := c.FormFile("file")

	mimeType := file.Header.Get("Content-Type")

	fileOpen, _ := file.Open()
	defer fileOpen.Close()

	fileData, _ := ioutil.ReadAll(fileOpen)

	// Encode ke base64
	data := base64.StdEncoding.EncodeToString(fileData)

	postBody, _ := json.Marshal(map[string]string{
		"fileName": fileName,
		"mimeType": mimeType,
		"data": data,
	})

	requestBody := bytes.NewBuffer(postBody)

	// post data
	res, err := http.Post(

"https://script.google.com/macros/s/AKfycbyKqGVU8bNGpMUKUEeNBWmUdy2ITPtJdl83U7E1WLoB1FDqhUQ7_sAGinMvwHDnaFa5Hg/exec",

		"application/json; charset=UTF-8",

		requestBody,
	)

	// apakah ada error?
	if err != nil {

		c.JSON(500, gin.H{
			"kode_error": "ERR-DRIVE",
			"pesan": "Gagal Upload",
		})

		return
	}

	// baca response
	hasilBody, _ := ioutil.ReadAll(res.Body)

	hasilString := string(hasilBody)

	// string → object
	var hasilJson map[string]interface{}

	json.Unmarshal(
		[]byte(hasilString),
		&hasilJson,
	)
	//ambil koneksi ke variabel db
	db := c.MustGet("db").(*gorm.DB)
	//membuat objek dokumen baru
	dokumenBaru :=models.Dokumen{
	NamaDokumen: hasilJson["filename"].(string),
	FileId: hasilJson["fileId"].(string),
	FileUrl: hasilJson["fileUrl"].(string),
	}
	//membuat record baru di dokumen
	hasilDokumen := db.Create(&dokumenBaru)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan": "Berhasil Upload",
		"data": hasilJson,
		"tersimpan":hasilDokumen.RowsAffected,
	})

	res.Body.Close()
}
// ======================
// TAMPIL DATA DOKUMEN
// ======================

func DriveTampil(c *gin.Context) {

	db := c.MustGet("db").(*gorm.DB)

	var dokumen []models.Dokumen

	db.Find(&dokumen)

	c.JSON(http.StatusOK, gin.H{
		"status": true,
		"pesan":  "Berhasil Tampil",
		"data":   dokumen,
	})
}


// ======================
// UNDUH FILE DRIVE
// ======================

func DriveUnduh(c *gin.Context) {

	id := c.Param("id")

	res, err := http.Get(
"https://script.google.com/macros/s/AKfycbyKqGVU8bNGpMUKUEeNBWmUdy2ITPtJdl83U7E1WLoB1FDqhUQ7_sAGinMvwHDnaFa5Hg/exec?id=" + id)

	if err != nil {

		c.JSON(500, gin.H{
			"status": false,
			"pesan":  "Gagal Unduh",
		})

		return
	}

	hasilBody, _ :=
	ioutil.ReadAll(res.Body)

	hasilString :=
	string(hasilBody)

	var hasilJson map[string]interface{}

	json.Unmarshal(
		[]byte(hasilString),
		&hasilJson,
	)

	fileBase64 :=
	hasilJson["file"].(string)

	mimeType :=
	hasilJson["mimeType"].(string)

	file, _ :=
	base64.StdEncoding.DecodeString(fileBase64)

	c.Writer.Header().
	Set("Content-Type", mimeType)

	c.Writer.Write(file)
}