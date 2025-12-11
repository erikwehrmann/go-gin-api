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

func main() {
	router := gin.Default()
	router.GET("/albums", getAlbums)

	router.Run("localhost:8000")
}

func getAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, albums)
}