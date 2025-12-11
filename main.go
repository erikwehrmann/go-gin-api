package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Defining the album type
type album struct {
	ID		 string	 `json:"id"`
	Title	 string	 `json:"title"`	
	Artist string	 `json:"artist"`
	Price	 float64 `json:"price"`
}

// Albums slice for seeding data
var albums = []album{
	{ID: "1", Title: "Appetite for Destruction", Artist: "Guns N' Roses", Price: 36.99},
	{ID: "2", Title: "Ten", Artist: "Pearl Jam", Price: 29.99},
	{ID: "3", Title: "London Calling", Artist: "The Clash", Price: 16.99},
}

// Router
func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)
	router.GET("/albums/:id", getAlbumByID)
	router.POST("/albums", postAlbums)

	router.Run("localhost:8000")
}

// Function that formats the context into JSON
func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}

// Add album to the existing data
func postAlbums(c *gin.Context) {
	var newAlbum album

	// Use BindJSON to bind the received JSON to the newAlbum var
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	// Add new album to slice
	albums = append(albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// Get an albums from the slice by its id and return it
func getAlbumByID(c *gin.Context) {
	id := c.Param("id")

	// Looping through albums to get the one with the matchign id
	for _, a := range albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}