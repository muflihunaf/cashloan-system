package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/muflihunaf/cashloan-system/config"
	"github.com/muflihunaf/cashloan-system/delivery/http"
	"github.com/muflihunaf/cashloan-system/domain"
	"github.com/muflihunaf/cashloan-system/middleware"
	"github.com/muflihunaf/cashloan-system/repository"
	"github.com/muflihunaf/cashloan-system/usecase"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	cfg := config.Load()

	db, err := gorm.Open(postgres.Open(cfg.DatabaseDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Auto-migrate all entities
	db.AutoMigrate(
		&domain.User{},
		&domain.Loan{},
		&domain.LoanApplication{},
		&domain.Payment{},
		&domain.RepaymentSchedule{},
		&domain.Penalty{},
	)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	loanRepo := repository.NewLoanRepository(db)
	loanAppRepo := repository.NewLoanApplicationRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	repaymentRepo := repository.NewRepaymentScheduleRepository(db)
	penaltyRepo := repository.NewPenaltyRepository(db)

	// Initialize usecases
	userUc := usecase.NewUserUsecase(userRepo, cfg.JWTSecret)
	loanUc := usecase.NewLoanUsecase(loanRepo, loanAppRepo, userRepo)
	paymentUc := usecase.NewPaymentUsecase(paymentRepo, repaymentRepo, penaltyRepo, loanRepo)
	adminUc := usecase.NewAdminUsecase(userRepo, loanRepo, loanAppRepo, paymentRepo)

	// Initialize middleware
	jwtMw := middleware.JWTAuth(cfg.JWTSecret)
	adminMw := middleware.AdminAuth()

	// Initialize Gin router
	r := gin.Default()

	// Register routes
	http.NewUserHandler(r, userUc, jwtMw)
	http.NewLoanHandler(r, loanUc, jwtMw)
	http.NewPaymentHandler(r, paymentUc, jwtMw)
	http.NewAdminHandler(r, adminUc, jwtMw, adminMw)

	// Health check
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Cashloan System running on :8080")
	r.Run(":8080")
}
