package app

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/iamkp/github-search-service/githubsearchpb"
	"github.com/iamkp/github-search-service/internal/config"
	"github.com/iamkp/github-search-service/internal/github"
	"github.com/iamkp/github-search-service/internal/logger"
	"github.com/iamkp/github-search-service/internal/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type App struct {
	cfg          config.Config
	grpcServer   *grpc.Server
	lis          net.Listener
	healthServer *health.Server
}

func New(cfg config.Config) (*App, error) {
	if cfg.GithubToken == "" {
		logger.Sugar().Warn("GITHUB_TOKEN is not set; GitHub rate limits will be very low.")
	}

	addr := ":" + cfg.Port
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	grpcServer := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			loggingUnaryInterceptor,
			recoveryUnaryInterceptor,
		),
	)

	searchClient := github.NewHTTPSearchClient(cfg.GithubToken)
	grpcService := service.NewGithubSearchServiceServer(searchClient)

	githubsearchpb.RegisterGithubSearchServiceServer(grpcServer, grpcService)

	healthServer := health.NewServer()
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus("githubsearch.GithubSearchService", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcServer, healthServer)

	reflection.Register(grpcServer)

	return &App{
		cfg:          cfg,
		grpcServer:   grpcServer,
		lis:          lis,
		healthServer: healthServer,
	}, nil
}

func (a *App) Run() error {
	addr := a.lis.Addr().String()
	logger.Sugar().Infow("GithubSearchService gRPC server listening", "addr", addr)
	return a.grpcServer.Serve(a.lis)
}

func (a *App) Shutdown(ctx context.Context) {
	a.healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
	a.healthServer.SetServingStatus("githubsearch.GithubSearchService", healthpb.HealthCheckResponse_NOT_SERVING)

	done := make(chan struct{})

	go func() {
		a.grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		logger.Sugar().Info("gRPC server stopped gracefully.")
	case <-ctx.Done():
		logger.Sugar().Warn("Graceful shutdown timed out. Forcing stop.")
		a.grpcServer.Stop()
	}
}

func (a *App) ShutdownWithTimeout(timeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	a.Shutdown(ctx)
}
