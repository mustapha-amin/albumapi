package services

import "albumapi/internal/models"

var albums = []models.Album{
	// Michael Jackson
	{
		ID:     "1",
		Title:  "Thriller",
		Artist: "Michael Jackson",
		Price:  39.99,
	},
	{
		ID:     "2",
		Title:  "Bad",
		Artist: "Michael Jackson",
		Price:  34.99,
	},
	{
		ID:     "3",
		Title:  "Off the Wall",
		Artist: "Michael Jackson",
		Price:  29.99,
	},

	// AC/DC
	{
		ID:     "4",
		Title:  "Back in Black",
		Artist: "AC/DC",
		Price:  29.99,
	},
	{
		ID:     "5",
		Title:  "Highway to Hell",
		Artist: "AC/DC",
		Price:  24.99,
	},

	// Pink Floyd
	{
		ID:     "6",
		Title:  "The Dark Side of the Moon",
		Artist: "Pink Floyd",
		Price:  34.50,
	},
	{
		ID:     "7",
		Title:  "Wish You Were Here",
		Artist: "Pink Floyd",
		Price:  31.99,
	},

	// The Beatles
	{
		ID:     "8",
		Title:  "Abbey Road",
		Artist: "The Beatles",
		Price:  27.99,
	},
	{
		ID:     "9",
		Title:  "Let It Be",
		Artist: "The Beatles",
		Price:  26.50,
	},

	// Fleetwood Mac
	{
		ID:     "10",
		Title:  "Rumours",
		Artist: "Fleetwood Mac",
		Price:  25.75,
	},
	{
		ID:     "11",
		Title:  "Tusk",
		Artist: "Fleetwood Mac",
		Price:  23.99,
	},
}
