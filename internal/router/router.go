package router

import (
	"time"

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
	movieRepository := postgres.NewMovieRepository(db)
	redisRepository := redisrepo.NewSeatLockRepository(redis)

	// Service
	authService := service.NewAuthService(userRepository)
	scheduleService := service.NewScheduleService(db, scheduleRepository, seatRepository)
	seatService := service.NewSeatService(redisRepository, seatRepository)
	transactionService := service.NewTransactionService(transactionRepository)
	movieService := service.NewMovieService(movieRepository)

	// Controller
	AuthController := controller.NewAuthController(authService, cfg.JWTSecret)
	scheduleController := controller.NewScheduleController(scheduleService)
	seatController := controller.NewSeatController(seatService)
	transactionController := controller.NewTransactionController(transactionService)
	movieController := controller.NewMovieController(movieService)

	r := gin.Default()
	api := r.Group("/api")

	// Rate Limiter Middleware
	publicLimiter := middleware.NewRateLimiter(
		redis,
		100,
		time.Minute,
	)

	authLimiter := middleware.NewRateLimiter(
		redis,
		5,
		time.Minute,
	)

	userLimiter := middleware.NewRateLimiter(
		redis,
		60,
		time.Minute,
	)

	auth := api.Group("/auth")
	auth.Use(authLimiter.Middleware(middleware.KeyByIP))
	{
		auth.POST("/register", AuthController.Register)
		auth.POST("/login", AuthController.Login)
	}

	// Public Routes
	api.GET("/movies", publicLimiter.Middleware(middleware.KeyByIP), movieController.GetMovies)
	api.GET("/schedules/:id/seats", publicLimiter.Middleware(middleware.KeyByIP), seatController.GetAvailableSeats)

	// User Routes butuh JWT
	api.Use(middleware.JWTAuth())
	api.Use(userLimiter.Middleware(middleware.KeyByUserID))

	api.GET("/schedules", middleware.AdminOnly(), scheduleController.List)
	api.POST("/schedules", middleware.AdminOnly(), scheduleController.Create)
	api.PUT("/schedules/:id", middleware.AdminOnly(), scheduleController.Update)
	api.DELETE("/schedules/:id", middleware.AdminOnly(), scheduleController.Delete)

	api.POST("/schedules/:schedule_id/seats/:seat_id/lock", seatController.Lock)
	api.POST("/schedules/:schedule_id/seats/:seat_id/unlock", seatController.Unlock)

	api.GET("/transactions/", transactionController.GetMyTransactions)
	api.POST("/transactions/checkout", transactionController.Checkout)
	api.POST("/transactions/confirm", transactionController.Confirm)
	api.GET("/transactions/:id", transactionController.GetByID)

	return r
}
