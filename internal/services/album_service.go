package services

import (
	"albumapi/internal/models"
	"slices"
	"strings"
)

func GetAlbums(artist string, price float64, limit int) []models.Album {
	result := []models.Album{}

	for _, a := range albums {
		if artist != "" && !strings.Contains(strings.ToLower(a.Artist), strings.ToLower(artist)) {
			continue
		}

		if price > 0 && a.Price < price {
			continue
		}

		if len(result) >= limit {
			break
		}

		result = append(result, a)
	}

	return result
}

func AddAlbum(newAlbum models.Album) (models.Album, bool) {
	if slices.Contains(albums, newAlbum) {
		return models.Album{}, false
	}

	albums = append(albums, newAlbum)
	return newAlbum, true
}

func GetAlbumByID(id string) (models.Album, bool) {
	for _, a := range albums {
		if a.ID == id {
			return a, true
		}
	}
	return models.Album{}, false
}

func DeleteAlbum(id string) bool {
	for i, a := range albums {
		if a.ID == id {
			albums = slices.Delete(albums, i, i+1)
			return true
		}
	}
	return false
}

func ReplaceAlbum(id string, updatedAlbum models.Album) (models.Album, bool) {
	for i, a := range albums {
		if a.ID == id {
			albums[i] = updatedAlbum
			return albums[i], true
		}
	}
	return models.Album{}, false
}

func EditAlbum(id string, fields map[string]any) (models.Album, bool) {
	for i, a := range albums {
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
			albums[i] = a
			return albums[i], true
		}
	}
	return models.Album{}, false
}
