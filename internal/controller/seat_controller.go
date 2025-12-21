package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
	"github.com/mrafid01/backend-test-mkp/internal/service"
)

type SeatController struct {
	s service.SeatService
}

func NewSeatController(s service.SeatService) *SeatController {
	return &SeatController{s: s}
}

func (h *SeatController) GetAvailableSeats(c *gin.Context) {
	scheduleID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid schedule id"})
		return
	}

	seats, err := h.s.GetAvailableSeats(c, scheduleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, dto.ToScheduleSeatResponses(seats))
}

func (h *SeatController) Lock(c *gin.Context) {
	scheduleID, err := uuid.Parse(c.Param("schedule_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid schedule id"})
		return
	}

	seatID, err := uuid.Parse(c.Param("seat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid seat id"})
		return
	}

	if err := h.s.LockSeat(c, scheduleID, seatID); err != nil {
		if err == service.ErrSeatAlreadyLocked {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusConflict, gin.H{"error": "seat already locked"})
		return
	}

	c.Status(http.StatusOK)
}

func (h *SeatController) Unlock(c *gin.Context) {
	scheduleID, err := uuid.Parse(c.Param("schedule_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid schedule id"})
		return
	}

	seatID, err := uuid.Parse(c.Param("seat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid seat id"})
		return
	}

	if err := h.s.ReleaseSeat(c, scheduleID, seatID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusOK)
}
