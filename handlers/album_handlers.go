package handlers

import (
	"albumapi/data"
	"albumapi/models"
	"albumapi/utils"
	"net/http"
	"slices"
	"strconv"
	"strings"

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

	result := []models.Album{}

	for _, a := range data.Albums {

		if artist != "" &&
			!strings.Contains(strings.ToLower(a.Artist), strings.ToLower(artist)) {
			continue
		}

		if price != "" && a.Price < priceFloat {
			continue
		}

		if len(result) >= limitInt {
			break
		}

		result = append(result, a)
	}

	c.JSON(http.StatusOK, utils.ApiResponse{
		Message: "Albums fetched",
		Data:    result,
	})
}

func AddAlbum(c *gin.Context) {
	var newAlbum models.Album
	err := c.BindJSON(&newAlbum)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if slices.Contains(data.Albums, newAlbum) {
		c.IndentedJSON(http.StatusConflict, gin.H{
			"error": "Album already exists",
		})
		return
	}
	data.Albums = append(data.Albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, utils.ApiResponse{
		Message: "Album created",
		Data:    newAlbum,
	})
}

func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	for _, a := range data.Albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{
		"error": "Album not found",
	})
}

func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	for i, a := range data.Albums {
		if a.ID == id {
			data.Albums = slices.Delete(data.Albums, i, i+1)
			c.IndentedJSON(http.StatusOK, utils.ApiResponse{
				Message: "Album deleted",
				Data:    nil,
			})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{
		"error": "Album not found",
	})
}

func ReplaceAlbum(c *gin.Context) {
	id := c.Param("id")

	var updatedAlbum models.Album
	if err := c.BindJSON(&updatedAlbum); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, a := range data.Albums {
		if a.ID == id {
			data.Albums[i] = updatedAlbum
			c.IndentedJSON(http.StatusOK, utils.ApiResponse{
				Message: "Album replaced",
				Data:    data.Albums[i],
			})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Album not found"})
}

func EditAlbum(c *gin.Context) {
	id := c.Param("id")

	var fields map[string]any
	if err := c.BindJSON(&fields); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, a := range data.Albums {
		if a.ID == id {
			if title, ok := fields["title"].(string); ok {
				a.Title = title
			}
			if artist, ok := fields["artist"].(string); ok {
				a.Artist = artist
			}
			if price, ok := fields["price"].(float64); ok {
				a.Price = price
			}
			data.Albums[i] = a
			c.IndentedJSON(http.StatusOK, utils.ApiResponse{
				Message: "Album updated",
				Data:    data.Albums[i],
			})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"error": "Album not found"})
}
