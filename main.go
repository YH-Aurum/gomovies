package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"gomovies/data"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// /healthz – används senare av Kubernetes för att se att appen lever
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func getAllMoviesHandler(c *gin.Context) {
	c.JSON(http.StatusOK, data.GetAllMovies())
}

func getSingleMovieHandler(c *gin.Context) {
	movie, err := data.GetSingleMovie(c.Param("id"))
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	c.IndentedJSON(http.StatusOK, movie)
}

func createMovieHandler(c *gin.Context) {
	var movie data.Movie
	if err := c.BindJSON(&movie); err != nil {
		return // BindJSON svarar 400 själv
	}
	if movie.Title == "" {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "title saknas"})
		return
	}
	movie.Id = 0
	movie, err := data.CreateMovie(movie)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusCreated, movie)
}

func updateMovieHandler(c *gin.Context) {
	id := c.Param("id")
	movie, err := data.GetSingleMovie(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	if err := c.BindJSON(&movie); err != nil {
		return
	}
	movie.Id, _ = strconv.Atoi(id)
	movie, err = data.UpdateMovie(movie)
	if err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, movie)
}

func deleteMovieHandler(c *gin.Context) {
	movie, err := data.GetSingleMovie(c.Param("id"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "not found"})
		return
	}
	if err := data.DeleteMovie(movie); err != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

var config = Config{}

func main() {
	readConfig(&config)

	data.Init(config.Database.File,
		config.Database.Server,
		config.Database.Database,
		config.Database.Username,
		config.Database.Password,
		config.Database.Port)

	r := gin.Default()
	r.GET("/healthz", healthHandler)
	r.GET("/api/movies", getAllMoviesHandler)
	r.GET("/api/movies/:id", getSingleMovieHandler)
	r.POST("/api/movies", createMovieHandler)
	r.PUT("/api/movies/:id", updateMovieHandler)
	r.DELETE("/api/movies/:id", deleteMovieHandler)

	// Lyssnar på port 8080
	if err := r.Run(); err != nil {
		fmt.Printf("failed to run server: %v", err)
	}
}
