package mapper

import (
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/dto"
)

func CheckoutRequestToTransaction(
	userID uuid.UUID,
	scheduleID uuid.UUID,
	totalPrice float64,
) domain.Transaction {
	return domain.Transaction{
		ID:         uuid.New(),
		UserID:     userID,
		ScheduleID: scheduleID,
		Status:     "PENDING",
		TotalPrice: totalPrice,
		CreatedAt:  time.Now(),
	}
}

func TransactionDomainToResponse(t domain.Transaction) dto.TransactionResponse {
	return dto.TransactionResponse{
		ID:         t.ID.String(),
		Status:     t.Status,
		TotalPrice: t.TotalPrice,
	}
}
