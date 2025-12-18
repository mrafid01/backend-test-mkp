package router

import (
	"github.com/gin-gonic/gin"
	"github.com/mrafid01/backend-test-mkp/internal/config"
	"github.com/mrafid01/backend-test-mkp/internal/controller"
	"github.com/mrafid01/backend-test-mkp/internal/middleware"
	"github.com/mrafid01/backend-test-mkp/internal/repository/postgres"
	redisrepo "github.com/mrafid01/backend-test-mkp/internal/repository/redis"
	"github.com/mrafid01/backend-test-mkp/internal/service"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

func Setup(db *gorm.DB, redis *redis.Client, cfg *config.Config) *gin.Engine {

	// Repository
	userRepository := postgres.NewUserRepository(db)
	scheduleRepository := postgres.NewScheduleRepository(db)
	seatRepository := postgres.NewSeatRepository(db)
	transactionRepository := postgres.NewTransactionRepository(db)
	redisRepository := redisrepo.NewSeatLockRepository(redis)

	authService := service.NewAuthService(userRepository)
	scheduleService := service.NewScheduleService(scheduleRepository)
	seatService := service.NewSeatService(redisRepository, seatRepository)
	transactionService := service.NewTransactionService(transactionRepository)

	AuthController := controller.NewAuthController(authService, cfg.JWTSecret)
	scheduleController := controller.NewScheduleController(scheduleService)
	seatController := controller.NewSeatController(seatService)
	transactionController := controller.NewTransactionController(transactionService)

	r := gin.Default()

	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/register", AuthController.Register)
		auth.POST("/login", AuthController.Login)
	}

	api.Use(middleware.JWTAuth())

	// api.GET("/movies", h.Movie.GetAll)
	// api.POST("/movies", middleware.AdminOnly(), h.Movie.Create)

	api.GET("/schedules", scheduleController.List)
	api.POST("/schedules", middleware.AdminOnly(), scheduleController.Create)
	api.PUT("/schedules/:id", middleware.AdminOnly(), scheduleController.Update)
	api.DELETE("/schedules/:id", middleware.AdminOnly(), scheduleController.Delete)

	api.GET("/schedules/:id/seats", seatController.GetAvailableSeats)
	api.POST("/seats/lock", seatController.Lock)
	api.POST("/seats/unlock", seatController.Unlock)

	api.GET("/transactions/", transactionController.GetMyTransactions)
	api.POST("/transactions/checkout", transactionController.Checkout)
	api.POST("/transactions/confirm", transactionController.Confirm)
	api.GET("/transactions/:id", transactionController.GetByID)

	return r
}
