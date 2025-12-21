package db

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/mrafid01/backend-test-mkp/internal/domain"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func RunSeeder(db *gorm.DB) {
	log.Println("🌱 running database seeder...")

	seedUsers(db)
	seedMovies(db)
	seedCinemasStudiosSeats(db)
	seedSchedulesAndSeats(db)
	seedTransactionsAndTickets(db)

	log.Println("✅ database seeding completed")
}

func seedUsers(db *gorm.DB) {
	var count int64
	db.Model(&domain.User{}).Count(&count)
	if count > 0 {
		log.Println("↩️ users already seeded")
		return
	}
	hash, _ := bcrypt.GenerateFromPassword(
		[]byte("password123"),
		bcrypt.DefaultCost,
	)

	users := make([]domain.User, 0, 10)
	for i := 1; i <= 10; i++ {
		users = append(users, domain.User{
			ID:           uuid.New(),
			Email:        "user" + strconv.Itoa(i) + "@mail.com",
			PasswordHash: string(hash),
			Role:         "USER",
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		})
	}

	db.Create(&users)
	log.Println("🌱 users seeded")
}

func seedMovies(db *gorm.DB) {
	var count int64
	db.Model(&domain.Movie{}).Count(&count)
	if count > 0 {
		log.Println("↩️ movies already seeded")
		return
	}

	var movies []domain.Movie
	for i := 1; i <= 10; i++ {
		movies = append(movies, domain.Movie{
			ID:              uuid.New(),
			Title:           "Movie " + strconv.Itoa(i),
			DurationMinutes: 90 + i,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		})
	}

	db.Create(&movies)
	log.Println("🌱 movies seeded")
}

func seedCinemasStudiosSeats(db *gorm.DB) {
	var count int64
	db.Model(&domain.Cinema{}).Count(&count)
	if count > 0 {
		log.Println("↩️ cinemas already seeded")
		return
	}

	for i := 1; i <= 10; i++ {
		cinema := domain.Cinema{
			ID:   uuid.New(),
			Name: "Cinema " + strconv.Itoa(i),
			City: "Jakarta",
		}
		db.Create(&cinema)

		for s := 1; s <= 2; s++ {
			studio := domain.Studio{
				ID:       uuid.New(),
				CinemaID: cinema.ID,
				Name:     "Studio " + strconv.Itoa(s),
			}
			db.Create(&studio)

			for seat := 1; seat <= 10; seat++ {
				db.Create(&domain.Seat{
					ID:       uuid.New(),
					StudioID: studio.ID,
					SeatCode: fmt.Sprintf("A%d", seat),
				})
			}
		}
	}

	log.Println("🌱 cinemas, studios, seats seeded")
}

func seedSchedulesAndSeats(db *gorm.DB) {
	var count int64
	db.Model(&domain.Schedule{}).Count(&count)
	if count > 0 {
		log.Println("↩️ schedules already seeded")
		return
	}

	var studios []domain.Studio
	db.Find(&studios)

	var movies []domain.Movie
	db.Find(&movies)

	for i := 0; i < 10; i++ {
		schedule := domain.Schedule{
			ID:        uuid.New(),
			MovieID:   movies[i%len(movies)].ID,
			StudioID:  studios[i%len(studios)].ID,
			StartTime: time.Now().Add(24 * time.Hour * time.Duration(i+1)),
			Price:     50000,
			Status:    "ACTIVE",
		}
		db.Create(&schedule)

		var seats []domain.Seat
		db.Where("studio_id = ?", schedule.StudioID).Find(&seats)

		for _, seat := range seats {
			db.Create(&domain.ScheduleSeat{
				ID:         uuid.New(),
				ScheduleID: schedule.ID,
				SeatID:     seat.ID,
				Status:     "AVAILABLE",
			})
		}
	}

	log.Println("🌱 schedules & schedule_seats seeded")
}

func seedTransactionsAndTickets(db *gorm.DB) {
	var count int64
	db.Model(&domain.Transaction{}).Count(&count)
	if count > 0 {
		log.Println("↩️ transactions already seeded")
		return
	}

	var users []domain.User
	var schedules []domain.Schedule
	db.Find(&users)
	db.Find(&schedules)

	for i := 0; i < 10; i++ {
		tx := domain.Transaction{
			ID:         uuid.New(),
			UserID:     users[i%len(users)].ID,
			ScheduleID: schedules[i%len(schedules)].ID,
			Status:     "SUCCESS",
			TotalPrice: 50000,
		}
		db.Create(&tx)

		var scheduleSeats []domain.ScheduleSeat
		db.Where("schedule_id = ?", tx.ScheduleID).Limit(2).Find(&scheduleSeats)

		for _, seat := range scheduleSeats {
			db.Create(&domain.Ticket{
				ID:            uuid.New(),
				TransactionID: tx.ID,
				SeatID:        seat.ID,
				Status:        "CONFIRMED",
				ScheduleID:    tx.ScheduleID,
			})
		}
	}

	log.Println("🌱 transactions & tickets seeded")
}
