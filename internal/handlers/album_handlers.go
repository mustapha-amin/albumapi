package handlers

import (
	"albumapi/internal/dto"
	"albumapi/internal/models"
	"albumapi/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAlbums(c *gin.Context) {
	artist := c.Query("artist")
	price := c.Query("price")
	limit := c.DefaultQuery("limit", "10")

	limitInt, err := strconv.Atoi(limit)
	if err != nil || limitInt <= 0 {
		limitInt = 10
	}

	priceFloat := 0.0
	if price != "" {
		priceFloat, _ = strconv.ParseFloat(price, 64)
	}

	result := services.GetAlbums(artist, priceFloat, limitInt)

	c.JSON(http.StatusOK, dto.ApiResponse{
		Message: "Albums fetched",
		Data:    result,
	})
}

func AddAlbum(c *gin.Context) {
	var newAlbum models.Album
	if err := c.BindJSON(&newAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	createdAlbum, ok := services.AddAlbum(newAlbum)
	if !ok {
		c.IndentedJSON(http.StatusConflict, gin.H{
			"error": "Album already exists",
		})
		return
	}

	c.IndentedJSON(http.StatusCreated, dto.ApiResponse{
		Message: "Album created",
		Data:    createdAlbum,
	})
}

func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	album, ok := services.GetAlbumByID(id)
	if !ok {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "Album not found",
		})
		return
	}

	c.IndentedJSON(http.StatusOK, album)
}

func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	if !services.DeleteAlbum(id) {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"error": "Album not found",
		})
		return
	}

	c.IndentedJSON(http.StatusOK, dto.ApiResponse{
		Message: "Album deleted",
		Data:    nil,
	})
}

func ReplaceAlbum(c *gin.Context) {
	id := c.Param("id")

	var updatedAlbum models.Album
	if err := c.BindJSON(&updatedAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, ok := services.ReplaceAlbum(id, updatedAlbum)
	if !ok {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Album not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, dto.ApiResponse{
		Message: "Album replaced",
		Data:    album,
	})
}

func EditAlbum(c *gin.Context) {
	id := c.Param("id")

	var fields map[string]any
	if err := c.BindJSON(&fields); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	album, ok := services.EditAlbum(id, fields)
	if !ok {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Album not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, dto.ApiResponse{
		Message: "Album updated",
		Data:    album,
	})
}
