package main

import (
	"context"
	"os"

	"github.com/gin-gonic/gin"

	taskdelivery "test-project/internal/modules/task/delivery"
	taskrepo "test-project/internal/modules/task/repository"
	taskusecase "test-project/internal/modules/task/usecase"
	userdelivery "test-project/internal/modules/user/delivery"
	userrepo "test-project/internal/modules/user/repository"
	userusecase "test-project/internal/modules/user/usecase"
	sharedmiddleware "test-project/internal/shared/middleware"
	"test-project/migrations"
	"test-project/pkg/config"
	"test-project/pkg/database"
	"test-project/pkg/logger"
)

func main() {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Errorf("config error: %v", err)
		os.Exit(1)
	}

	pool, err := database.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Errorf("db connection error: %v", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := database.Migrate(context.Background(), pool, migrations.FS); err != nil {
		log.Errorf("migration error: %v", err)
		os.Exit(1)
	}

	taskRepo := taskrepo.NewTaskRepo(pool)
	taskTx := taskrepo.NewTxManager(pool)
	userRepo := userrepo.NewUserRepo(pool)
	ledgerRepo := userrepo.NewLedgerRepo(pool)

	authService := userusecase.NewAuthService(
		userRepo,
		cfg.TelegramBotToken,
		cfg.JWTSecret,
		cfg.TokenTTL,
		cfg.InitDataTTL,
		cfg.DevMode,
	)
	userService := userusecase.NewService(userRepo, ledgerRepo)
	taskService := taskusecase.NewService(taskRepo, taskTx)

	userHandler := userdelivery.NewHandler(authService, userService)
	taskHandler := taskdelivery.NewHandler(taskService)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := router.Group("/api/v1")
	userdelivery.RegisterPublicRoutes(v1, userHandler)

	authed := v1.Group("")
	authed.Use(sharedmiddleware.AuthMiddleware(cfg.JWTSecret))
	userdelivery.RegisterProtectedRoutes(authed, userHandler)
	taskdelivery.RegisterRoutes(authed, taskHandler)

	log.Infof("starting server on %s", cfg.HTTPAddr)
	if err := router.Run(cfg.HTTPAddr); err != nil {
		log.Errorf("server error: %v", err)
		os.Exit(1)
	}
}
