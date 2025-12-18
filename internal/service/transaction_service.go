package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
)

type TransactionService interface {
	Checkout(ctx context.Context, userID, scheduleID uuid.UUID, seatIDs []string) (*domain.Transaction, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error)
	ConfirmPayment(ctx context.Context, txID uuid.UUID) error
}

type transactionService struct {
	TransactionRepo postgres.TransactionRepository
}

func NewTransactionService(TransactionRepo postgres.TransactionRepository) TransactionService {
	return &transactionService{
		TransactionRepo: TransactionRepo,
	}
}

func (u *transactionService) Checkout(ctx context.Context, userID, scheduleID uuid.UUID, scheduleSeatIDs []string) (*domain.Transaction, error) {
	var result *domain.Transaction

	err := u.TransactionRepo.WithTransaction(ctx, func(txRepo postgres.TransactionRepository) error {
		schedule, err := txRepo.GetScheduleByID(ctx, scheduleID)
		if err != nil {
			return err
		}
		if schedule.Status == "CANCELLED" {
			return errors.New("schedule cancelled")
		}

		totalPrice := float64(len(scheduleSeatIDs)) * schedule.Price

		tx := &domain.Transaction{
			ID:         uuid.New(),
			UserID:     userID,
			ScheduleID: scheduleID,
			Status:     "PENDING",
			TotalPrice: totalPrice,
			CreatedAt:  time.Now(),
		}

		if err := txRepo.Create(ctx, tx); err != nil {
			return err
		}

		if err := txRepo.CreateTickets(ctx, tx.ID, scheduleID, scheduleSeatIDs); err != nil {
			return err
		}

		if err := txRepo.MarkSeatsBooked(ctx, scheduleID, scheduleSeatIDs); err != nil {
			return err
		}

		// Integrasi payment gateway harusnya disini
		// Menunggu callback dari payment gateway

		result = tx
		return nil
	})

	return result, err
}

func (u *transactionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	return u.TransactionRepo.GetByID(ctx, id)
}

func (u *transactionService) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	return u.TransactionRepo.GetByUserID(ctx, userID)
}

func (u *transactionService) ConfirmPayment(ctx context.Context, txID uuid.UUID) error {
	// Ini adalah function untuk callback payment gateway
	return u.TransactionRepo.UpdateStatus(ctx, txID, "SUCCESS")
}
