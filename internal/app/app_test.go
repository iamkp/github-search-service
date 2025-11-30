package app

import (
	"context"
	"testing"
	"time"

	"github.com/iamkp/github-search-service/internal/config"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func TestAppHealthStatusLifecycle(t *testing.T) {
	cfg := config.Config{
		Port:        "0",
		GithubToken: "",
	}

	a, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	resp, err := a.healthServer.Check(context.Background(), &grpc_health_v1.HealthCheckRequest{
		Service: "githubsearch.GithubSearchService",
	})
	if err != nil {
		t.Fatalf("health check failed: %v", err)
	}
	if resp.GetStatus() != grpc_health_v1.HealthCheckResponse_SERVING {
		t.Fatalf("expected SERVING, got %v", resp.GetStatus())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	a.Shutdown(ctx)

	resp2, err := a.healthServer.Check(context.Background(), &grpc_health_v1.HealthCheckRequest{
		Service: "githubsearch.GithubSearchService",
	})
	if err != nil {
		t.Fatalf("health check after shutdown failed: %v", err)
	}
	if resp2.GetStatus() != grpc_health_v1.HealthCheckResponse_NOT_SERVING {
		t.Fatalf("expected NOT_SERVING after shutdown, got %v", resp2.GetStatus())
	}
}
