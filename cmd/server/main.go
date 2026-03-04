package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	config "github.com/vuhoangnam/agnos-middleware/internal/configs"
	"github.com/vuhoangnam/agnos-middleware/internal/controller"
	"github.com/vuhoangnam/agnos-middleware/internal/middleware"
	"github.com/vuhoangnam/agnos-middleware/internal/repository"
	"github.com/vuhoangnam/agnos-middleware/internal/routes"
	"github.com/vuhoangnam/agnos-middleware/internal/service"
	"github.com/vuhoangnam/agnos-middleware/pkg/database"
	"github.com/vuhoangnam/agnos-middleware/pkg/token"
)

func main() {

	// Load config
	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal("Can not load config file: ", err)
	}

	log.Println("Config loaded successfully")

	// Connect to database
	db := database.ConnectPostgres(&cfg)

	// If server down, database will close
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// Run migration
	database.RunAutoMigrate(db)

	// Set access token's duration
	accessDuration, err := time.ParseDuration(cfg.AccessTokenDuration.String())

	if err != nil {
		log.Fatal("Invalid access token duration")
	}

	// Set refresh token's duration
	refreshDuration, err := time.ParseDuration(cfg.RefreshTokenDuration.String())

	if err != nil {
		log.Fatal("Invalid refresh token duration")
	}

	// Create gin
	app := gin.New()

	// Set rate limit
	app.Use(middleware.NewRateLimiter(100, time.Minute))

	// Run log and recovery
	app.Use(gin.Logger(), gin.Recovery())

	// Set globa error
	app.Use(middleware.GlobalErrorHandler())

	// Set token
	tokenMaster := token.NewToken(
		cfg.AccessTokenSecret,
		cfg.RefreshTokenSecret,
		accessDuration,
		refreshDuration,
	)

	// ---------------------------REPOSITORY-------------------------
	staffRepo := repository.NewStaffRepository(db)
	patientRepo := repository.NewPatientRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	// ---------------------------SERVICE----------------------------
	staffService := service.NewStaffService(staffRepo, tokenMaster, sessionRepo)
	hisClientService := service.NewHISCLient(cfg.HospitalBaseURL)
	patientService := service.NewPatientService(patientRepo, hisClientService)

	// ---------------------------CONTROLLER------------------------
	staffController := controller.NewStaffController(staffService)
	patientController := controller.NewPatientController(patientService)

	// Set up routes
	routes.Setup(app, staffController, patientController, tokenMaster)

	// Set up port
	port := cfg.Port
	if port == "" {
		port = "8080"
	}
	if port[0] != ':' {
		port = ":" + port
	}

	srv := &http.Server{
		Addr:    port,
		Handler: app,
	}

	// Starting the server in a goroutine prevents the main thread from remaining idle at ListenAndServe,
	// allowing it to move down to listen for the server shutdown signal
	go func() {
		log.Printf("Server starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Panic(err)
		}
	}()

	// Create channel quit
	quit := make(chan os.Signal, 1)

	// Notify will capture events such as when user ctrcl + c or want shutdown server
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// The main stream will be waited at this line until an interrupt signal is received.
	<-quit
	log.Println("Shutting down server")

	// Implement a secure server shutdown with a 5-second deadline
	// If there are still unprocessed requests after 5 seconds, the server will still shut down
	// Server will refuse to accept any new requests during this period.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	// Shutwon server
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Shut down server failed: ", err)
	}
	log.Println("Shutdown server successful")
}
