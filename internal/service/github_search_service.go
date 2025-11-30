package service

import (
	"context"
	"fmt"

	"github.com/iamkp/github-search-service/githubsearchpb"
	apperrors "github.com/iamkp/github-search-service/internal/errors"
	githubclient "github.com/iamkp/github-search-service/internal/github"
	"github.com/iamkp/github-search-service/internal/logger"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GithubSearchServiceServer struct {
	githubsearchpb.UnimplementedGithubSearchServiceServer
	SearchClient githubclient.SearchClient
}

func NewGithubSearchServiceServer(searchClient githubclient.SearchClient) *GithubSearchServiceServer {
	return &GithubSearchServiceServer{
		SearchClient: searchClient,
	}
}

func (s *GithubSearchServiceServer) Search(
	ctx context.Context,
	req *githubsearchpb.SearchRequest,
) (*githubsearchpb.SearchResponse, error) {

	searchTerm := req.GetSearchTerm()
	user := req.GetUser()

	logger.Logger().Info("incoming_search_request",
		zap.String("search_term", searchTerm),
		zap.String("user", user),
	)

	if searchTerm == "" {
		logger.Logger().Warn("missing_search_term")
		return nil, status.Error(codes.InvalidArgument, "search_term is required")
	}

	query := searchTerm
	if user != "" {
		query = fmt.Sprintf("%s user:%s", query, user)
	}

	logger.Logger().Debug("built_github_query", zap.String("query", query))

	params := githubclient.SearchParams{
		Query:   query,
		PerPage: 20,
		Page:    1,
	}

	results, err := s.SearchClient.SearchCode(ctx, params)
	if err != nil {
		logger.Logger().Error("github_search_failed",
			zap.String("query", query),
			zap.Error(err),
		)
		return nil, apperrors.MapToGRPC(err)
	}

	logger.Logger().Info("github_search_success",
		zap.Int("result_count", len(results)),
	)

	resp := &githubsearchpb.SearchResponse{
		Results: make([]*githubsearchpb.Result, 0, len(results)),
	}

	for _, r := range results {
		resp.Results = append(resp.Results, &githubsearchpb.Result{
			FileUrl: r.FileURL,
			Repo:    r.RepoFullName,
		})
	}

	logger.Logger().Debug("finished_search_request",
		zap.Int("response_count", len(resp.Results)),
	)

	return resp, nil
}
