package main

import (
	"io"
	"log"
	"net/http"
	"time"

	"github.com/TristanJacobFr/DroplyBackend/internal/database"
	"github.com/TristanJacobFr/DroplyBackend/internal/repository"
	"github.com/TristanJacobFr/DroplyBackend/internal/storage"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	localstorage := new(storage.LocalStorage)
	db, err := database.Open("data/droply.db")

	if err != nil {
		log.Fatal("Unable to start the DB")
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Unable to migrate the DB: %v", err)
	}

	fr := repository.NewFileRepository(db, *&localstorage)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	r.POST("/upload", func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err,
			})
		}
		source, err := file.Open()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "The server was unable to read the file",
			})
		}

		content, err := io.ReadAll(source)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "AA",
			})
		}

		fileId := fr.RegisterNewFile(file.Filename, time.Date(2050, 1, 1, 1, 1, 1, 1, time.UTC), content)
		c.JSON(http.StatusOK, gin.H{
			"fileId": fileId,
		})
	})

	r.Run()
}
