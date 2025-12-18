package dto

import "time"

type CheckoutRequest struct {
	ScheduleID      string   `json:"schedule_id" binding:"required,uuid"`
	ScheduleSeatIDs []string `json:"seat_ids" binding:"required,min=1"`
	// TotalPrice float64  `json:"total_price" binding:"required,gt=0"`
}

type ConfirmTransactionRequest struct {
	// status dikirim payment gateway (dummy untuk sekarang)
	ID     string `json:"id" binding:"required"`
	Status string `json:"status" binding:"required,oneof=SUCCESS FAILED"`
}

type TransactionResponse struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	ScheduleID string    `json:"schedule_id"`
	Status     string    `json:"status"`
	TotalPrice float64   `json:"total_price"`
	CreatedAt  time.Time `json:"created_at"`
}
