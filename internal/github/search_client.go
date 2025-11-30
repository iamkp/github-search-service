package github

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/iamkp/github-search-service/internal/logger"
	"go.uber.org/zap"
)

type SearchResult struct {
	FileURL      string
	RepoFullName string
}

type SearchParams struct {
	Query   string
	PerPage int
	Page    int
}

type SearchClient interface {
	SearchCode(ctx context.Context, params SearchParams) ([]SearchResult, error)
}

type Config struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

type client struct {
	httpClient *http.Client
	baseURL    string
	token      string
}

func NewClient(cfg Config) SearchClient {
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	logger.Logger().Info("initialized GitHub client",
		zap.String("base_url", baseURL),
		zap.Duration("timeout", timeout),
		zap.Bool("has_token", cfg.Token != ""),
	)

	return &client{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    baseURL,
		token:      cfg.Token,
	}
}

func NewHTTPSearchClient(token string) SearchClient {
	return NewClient(Config{
		Token: token,
	})
}

type APIError struct {
	StatusCode int
	Message    string
	Body       string
}

func (e *APIError) Error() string {
	if e.Body != "" {
		return fmt.Sprintf("GitHub API error: status=%d message=%s body=%s", e.StatusCode, e.Message, e.Body)
	}
	return fmt.Sprintf("GitHub API error: status=%d message=%s", e.StatusCode, e.Message)
}

type githubSearchResponse struct {
	Items []struct {
		HTMLURL    string `json:"html_url"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	} `json:"items"`
}

func (c *client) SearchCode(
	ctx context.Context,
	params SearchParams,
) ([]SearchResult, error) {
	if params.Query == "" {
		return nil, fmt.Errorf("query is required")
	}

	if params.PerPage <= 0 {
		params.PerPage = 10
	}
	if params.Page <= 0 {
		params.Page = 1
	}

	logger.Logger().Info("github_search_request",
		zap.String("query", params.Query),
		zap.Int("per_page", params.PerPage),
		zap.Int("page", params.Page),
	)

	req, err := c.buildSearchCodeRequest(ctx, params)
	if err != nil {
		logger.Logger().Error("failed_to_build_github_request",
			zap.Error(err),
		)
		return nil, err
	}

	resp, err := c.doRequest(req)
	if err != nil {
		logger.Logger().Error("github_http_request_failed",
			zap.String("url", req.URL.String()),
			zap.Error(err),
		)
		return nil, err
	}
	defer resp.Body.Close()

	results, err := parseSearchCodeResponse(resp)
	if err != nil {
		if apiErr, ok := err.(*APIError); ok {
			logger.Logger().Error("github_api_error",
				zap.Int("status_code", apiErr.StatusCode),
				zap.String("message", apiErr.Message),
				zap.String("body", apiErr.Body),
			)
		} else {
			logger.Logger().Error("github_response_parse_error",
				zap.Error(err),
			)
		}
		return nil, err
	}

	logger.Logger().Info("github_search_success",
		zap.Int("result_count", len(results)),
	)

	return results, nil
}

func (c *client) buildSearchCodeRequest(ctx context.Context, params SearchParams) (*http.Request, error) {
	endpoint := fmt.Sprintf("%s/search/code", c.baseURL)

	queryParams := url.Values{}
	queryParams.Set("q", params.Query)
	queryParams.Set("per_page", fmt.Sprintf("%d", params.PerPage))
	queryParams.Set("page", fmt.Sprintf("%d", params.Page))

	fullURL := endpoint + "?" + queryParams.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "github-search-grpc-service")

	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	logger.Logger().Debug("built_github_request",
		zap.String("method", req.Method),
		zap.String("url", fullURL),
		zap.Bool("has_auth", c.token != ""),
	)

	return req, nil
}

func (c *client) doRequest(req *http.Request) (*http.Response, error) {
	start := time.Now()
	resp, err := c.httpClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		logger.Logger().Error("github_http_do_failed",
			zap.String("url", req.URL.String()),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return nil, fmt.Errorf("calling GitHub API: %w", err)
	}

	logger.Logger().Info("github_http_response",
		zap.String("url", req.URL.String()),
		zap.Duration("duration", duration),
		zap.Int("status_code", resp.StatusCode),
	)

	return resp, nil
}

func parseSearchCodeResponse(resp *http.Response) ([]SearchResult, error) {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		bodySnippet := string(bodyBytes)

		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			Body:       bodySnippet,
		}

		switch resp.StatusCode {
		case http.StatusForbidden:
			apiErr.Message = "forbidden or rate limited"
		case http.StatusUnauthorized:
			apiErr.Message = "unauthorized (check GITHUB_TOKEN)"
		case http.StatusBadRequest:
			apiErr.Message = "bad request to GitHub API"
		case http.StatusNotFound:
			apiErr.Message = "resource not found on GitHub"
		default:
			apiErr.Message = "unexpected status from GitHub"
		}

		return nil, apiErr
	}

	var ghResp githubSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&ghResp); err != nil {
		return nil, fmt.Errorf("decoding GitHub response: %w", err)
	}

	results := make([]SearchResult, 0, len(ghResp.Items))
	for _, item := range ghResp.Items {
		results = append(results, SearchResult{
			FileURL:      item.HTMLURL,
			RepoFullName: item.Repository.FullName,
		})
	}

	return results, nil
}
