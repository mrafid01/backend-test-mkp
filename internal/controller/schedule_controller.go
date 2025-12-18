package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
	"github.com/mrafid01/backend-test-mkp/internal/service"
)

type ScheduleController struct {
	s service.ScheduleService
}

func NewScheduleController(s service.ScheduleService) *ScheduleController {
	return &ScheduleController{s: s}
}

func (h *ScheduleController) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var req dto.CreateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	movieID, err := uuid.Parse(req.MovieID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid movie_id",
		})
		return
	}

	studioID, err := uuid.Parse(req.StudioID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid studio_id",
		})
		return
	}

	if err := h.s.Create(
		ctx,
		movieID,
		studioID,
		req.StartTime,
		req.Price,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "schedule created successfully",
	})
}

func (h *ScheduleController) List(c *gin.Context) {
	ctx := c.Request.Context()

	cinemaIDStr := c.DefaultQuery("cinema_id", "")

	data, err := h.s.List(ctx, cinemaIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, data)
}

func (h *ScheduleController) GetByID(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid schedule id",
		})
		return
	}

	schedule, err := h.s.GetByID(ctx, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "schedule not found",
		})
		return
	}

	c.JSON(http.StatusOK, schedule)
}

func (h *ScheduleController) Update(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid schedule id",
		})
		return
	}

	var req dto.UpdateScheduleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := h.s.Update(ctx, id, req); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "schedule updated successfully",
	})
}

func (h *ScheduleController) Delete(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid schedule id",
		})
		return
	}

	if err := h.s.Delete(ctx, id); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "schedule deleted successfully",
	})
}

func (h *ScheduleController) Cancel(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid schedule id",
		})
		return
	}

	if err := h.s.Cancel(ctx, id); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "schedule cancelled successfully",
	})
}
