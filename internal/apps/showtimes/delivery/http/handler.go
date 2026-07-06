package http

import (
	"mkp-backend-test/internal/apps/showtimes/application/usecase"
	"mkp-backend-test/internal/apps/showtimes/domain/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ShowtimeHandler struct {
	Usecase *usecase.ShowtimeUsecase
}

func (h *ShowtimeHandler) Create(c *gin.Context) {
	var s model.Showtime
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Usecase.CreateShowtime(&s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to insert data", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, s)
}

func (h *ShowtimeHandler) GetAll(c *gin.Context) {
	showtimes, err := h.Usecase.GetAllShowtimes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch data"})
		return
	}
	c.JSON(http.StatusOK, showtimes)
}

func (h *ShowtimeHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var s model.Showtime
	if err := c.ShouldBindJSON(&s); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Usecase.UpdateShowtime(id, &s); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update data", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Showtime updated successfully"})
}

func (h *ShowtimeHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.Usecase.DeleteShowtime(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete data", "detail": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Showtime deleted successfully"})
}

func (h *ShowtimeHandler) GetMovies(c *gin.Context) {
	movies, err := h.Usecase.GetMovies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch movies"})
		return
	}
	c.JSON(http.StatusOK, movies)
}

func (h *ShowtimeHandler) GetStudios(c *gin.Context) {
	studios, err := h.Usecase.GetStudios()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch studios"})
		return
	}
	c.JSON(http.StatusOK, studios)
}
