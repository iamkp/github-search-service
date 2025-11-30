package main

import (
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/iamkp/github-search-service/internal/app"
	"github.com/iamkp/github-search-service/internal/config"
	"github.com/iamkp/github-search-service/internal/logger"
)

func main() {
	logger.Init()
	logger.Sugar().Info("Github Search Service logger initialized")

	_ = godotenv.Load()

	cfg := config.FromEnv()
	logger.Sugar().Infow("Loaded configuration",
		"port", cfg.Port,
		"github_token_set", cfg.GithubToken != "",
	)

	application, err := app.New(cfg)
	if err != nil {
		logger.Sugar().Fatalf("Failed to initialize application: %v", err)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := application.Run(); err != nil {
			logger.Sugar().Fatalf("Server exited with error: %v", err)
		}
	}()

	sig := <-stop
	logger.Sugar().Infow("Received shutdown signal", "signal", sig.String())

	application.ShutdownWithTimeout(10 * time.Second)

	logger.Sugar().Info("Github Search Service shutdown complete.")
}
