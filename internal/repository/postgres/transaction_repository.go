package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(ctx context.Context, tx *domain.Transaction) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByUserID(ctx context.Context, userid uuid.UUID) ([]domain.Transaction, error)
	WithTransaction(ctx context.Context, fn func(txRepo TransactionRepository) error) error
	CreateTickets(ctx context.Context, txID, scheduleID uuid.UUID, seats []string) error
	MarkSeatsBooked(ctx context.Context, seatIDs []string) error
	GetScheduleByID(ctx context.Context, id uuid.UUID) (domain.Schedule, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{
		db: db,
	}
}

func (r *transactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	if tx.ID == uuid.Nil {
		tx.ID = uuid.New()
	}

	return r.db.WithContext(ctx).
		Create(tx).
		Error
}

func (r *transactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	var tx domain.Transaction

	err := r.db.WithContext(ctx).
		First(&tx, "id = ?", id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	return &tx, err
}

func (r *transactionRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.Transaction, error) {
	var txs []domain.Transaction

	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&txs).
		Error

	return txs, err
}

func (r *transactionRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	result := r.db.WithContext(ctx).
		Model(&domain.Transaction{}).
		Where("id = ?", id).
		Update("status", status)

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return result.Error
}

func (r *transactionRepository) WithTransaction(ctx context.Context, fn func(txRepo TransactionRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&transactionRepository{db: tx})
	})
}

func (r *transactionRepository) CreateTickets(ctx context.Context, txID, scheduleID uuid.UUID, seats []string) error {
	var tickets []domain.Ticket

	for _, seat := range seats {
		seatID, err := uuid.Parse(seat)
		if err != nil {
			return err
		}
		tickets = append(tickets, domain.Ticket{
			ID:            uuid.New(),
			TransactionID: txID,
			ScheduleID:    scheduleID,
			SeatID:        seatID,
			CreatedAt:     time.Now(),
		})
	}

	return r.db.WithContext(ctx).Create(&tickets).Error
}

func (r *transactionRepository) MarkSeatsBooked(ctx context.Context, seatIDs []string) error {
	return r.db.WithContext(ctx).
		Model(&domain.Seat{}).
		Where("id IN ?", seatIDs).
		Update("status", "BOOKED").
		Error
}

func (r *transactionRepository) GetScheduleByID(ctx context.Context, id uuid.UUID) (domain.Schedule, error) {
	var schedule domain.Schedule

	err := r.db.WithContext(ctx).
		First(&schedule, "id = ?", id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Schedule{}, err
	}

	return schedule, err
}
