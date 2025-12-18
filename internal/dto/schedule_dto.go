package dto

import "time"

type CreateScheduleRequest struct {
	MovieID   string    `json:"movie_id" binding:"required,uuid"`
	StudioID  string    `json:"studio_id" binding:"required,uuid"`
	StartTime time.Time `json:"start_time" binding:"required"`
	Price     float64   `json:"price" binding:"required,min=0"`
}

type UpdateScheduleRequest struct {
	MovieID   *string    `json:"movie_id" binding:"omitempty,uuid"`
	StudioID  *string    `json:"studio_id" binding:"omitempty,uuid"`
	StartTime *time.Time `json:"start_time" binding:"omitempty"`
	Price     *float64   `json:"price" binding:"omitempty,min=0"`
}

type ScheduleResponse struct {
	ID        string    `json:"id"`
	MovieID   string    `json:"movie_id"`
	StudioID  string    `json:"studio_id"`
	StartTime time.Time `json:"start_time"`
	Price     float64   `json:"price"`
}
