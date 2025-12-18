package dto

import "github.com/mrafid01/backend-test-mkp/internal/domain"

type SeatResponse struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

type ScheduleSeatResponse struct {
	ID       string `json:"id"`
	SeatID   string `json:"seat_id"`
	SeatCode string `json:"seat_code"`
	Status   string `json:"status"`
}

type LockSeatRequest struct {
	ScheduleID string   `json:"schedule_id" binding:"required,uuid"`
	SeatIDs    []string `json:"seat_ids" binding:"required,min=1"`
}

type UnlockSeatRequest struct {
	ScheduleID string   `json:"schedule_id" binding:"required,uuid"`
	SeatIDs    []string `json:"seat_ids" binding:"required,min=1"`
}

func ToScheduleSeatResponses(seats []domain.ScheduleSeat) []ScheduleSeatResponse {
	result := make([]ScheduleSeatResponse, 0, len(seats))
	for _, s := range seats {
		result = append(result, ScheduleSeatResponse{
			ID:       s.ID.String(),
			SeatID:   s.SeatID.String(),
			SeatCode: s.Seat.SeatCode,
			Status:   s.Status,
		})
	}
	return result
}
