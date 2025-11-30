package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/iamkp/github-search-service/githubsearchpb"
	"github.com/iamkp/github-search-service/internal/logger"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	logger.Init()
	log := logger.Sugar()

	if len(os.Args) < 2 {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {
	case "search":
		fs := flag.NewFlagSet("search", flag.ExitOnError)
		addr := fs.String("addr", "localhost:50051", "gRPC server address")
		term := fs.String("term", "", "Search term (required)")
		user := fs.String("user", "", "GitHub user filter (optional)")
		timeout := fs.Duration("timeout", 10*time.Second, "Request timeout")

		_ = fs.Parse(os.Args[2:])

		if *term == "" {
			log.Fatal("search command requires --term")
		}

		log.Infow("Client search starting",
			"addr", *addr,
			"search_term", *term,
			"user", *user,
			"timeout", timeout.String(),
		)

		conn, err := grpc.Dial(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatalw("Failed to connect to gRPC server", "addr", *addr, "error", err)
		}
		defer conn.Close()

		client := githubsearchpb.NewGithubSearchServiceClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()

		req := &githubsearchpb.SearchRequest{
			SearchTerm: *term,
			User:       *user,
		}

		resp, err := client.Search(ctx, req)
		if err != nil {
			log.Fatalw("Search RPC failed", "error", err)
		}

		log.Infow("Search RPC succeeded", "results", len(resp.Results))

		fmt.Printf("Found %d results\n\n", len(resp.Results))
		for i, r := range resp.Results {
			fmt.Printf("%2d. Repo: %s\n    File: %s\n", i+1, r.GetRepo(), r.GetFileUrl())
		}

	case "health":
		fs := flag.NewFlagSet("health", flag.ExitOnError)
		addr := fs.String("addr", "localhost:50051", "gRPC server address")
		timeout := fs.Duration("timeout", 5*time.Second, "request timeout")
		_ = fs.Parse(os.Args[2:])

		log.Infow("Client health starting",
			"addr", *addr,
			"timeout", timeout.String(),
		)

		conn, err := grpc.Dial(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatalw("Failed to connect to gRPC server", "addr", *addr, "error", err)
		}
		defer conn.Close()

		healthClient := grpc_health_v1.NewHealthClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()

		req := &grpc_health_v1.HealthCheckRequest{
			Service: "githubsearch.GithubSearchService",
		}

		resp, err := healthClient.Check(ctx, req)
		if err != nil {
			log.Fatalw("HealthCheck RPC failed", "error", err)
		}

		log.Infow("HealthCheck RPC succeeded", "status", resp.Status.String())
		fmt.Println("Health:", resp.Status.String())

	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printHelp()
	}
}

func printHelp() {
	fmt.Println(`
Usage:
  github-client <command> [options]

Commands:
  search   Run a GitHub code search
  health   Check health of the gRPC server

Examples:
  go run ./cmd/client search --term="language:go grpc"
  go run ./cmd/client search --term="foo" --user="grpc"
  go run ./cmd/client health`)
}
