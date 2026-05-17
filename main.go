package main

import (
	"albumapi/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/albums", handlers.GetAlbums)
	router.GET("/albums/:id", handlers.GetAlbumByID)
	router.POST("/albums", handlers.AddAlbum)
	router.DELETE("/albums/:id", handlers.DeleteAlbum)
	router.Run("localhost:6000")
}
