package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/service"
)

type MovieController struct {
	s service.MovieService
}

func NewMovieController(s service.MovieService) *MovieController {
	return &MovieController{s: s}
}

func (h *MovieController) GetMovies(c *gin.Context) {
	cinemaIDStr := c.Query("cinema_id")
	if cinemaIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "cinema_id query param is required",
		})
		return
	}

	cinemaID, err := uuid.Parse(cinemaIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid cinema_id",
		})
		return
	}

	movies, err := h.s.GetByCinema(c, cinemaID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, movies)
}
