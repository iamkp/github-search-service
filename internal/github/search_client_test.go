package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSearchCode_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		if q != "foo user:bar" {
			t.Errorf("expected query q=foo user:bar, got %q", q)
		}

		perPage := r.URL.Query().Get("per_page")
		if perPage != "10" {
			t.Errorf("expected per_page=10, got %q", perPage)
		}

		page := r.URL.Query().Get("page")
		if page != "2" {
			t.Errorf("expected page=2, got %q", page)
		}

		resp := githubSearchResponse{
			Items: []struct {
				HTMLURL    string `json:"html_url"`
				Repository struct {
					FullName string `json:"full_name"`
				} `json:"repository"`
			}{
				{
					HTMLURL: "https://example.com/file1",
					Repository: struct {
						FullName string `json:"full_name"`
					}{FullName: "owner/repo1"},
				},
			},
		}

		_ = json.NewEncoder(w).Encode(resp)
	})

	server := httptest.NewServer(handler)
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
		Token:   "dummy-token",
		Timeout: 2 * time.Second,
	})

	results, err := client.SearchCode(context.Background(), SearchParams{
		Query:   "foo user:bar",
		PerPage: 10,
		Page:    2,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].FileURL != "https://example.com/file1" {
		t.Errorf("unexpected FileURL: %s", results[0].FileURL)
	}
	if results[0].RepoFullName != "owner/repo1" {
		t.Errorf("unexpected RepoFullName: %s", results[0].RepoFullName)
	}
}

func TestSearchCode_Forbidden(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
	})

	_, err := client.SearchCode(context.Background(), SearchParams{
		Query: "foo",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}

	if apiErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, apiErr.StatusCode)
	}
}

func TestSearchCode_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
	})

	_, err := client.SearchCode(context.Background(), SearchParams{
		Query: "foo",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("expected *APIError, got %T", err)
	}

	if apiErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, apiErr.StatusCode)
	}
}

func TestSearchCode_DecodingError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{invalid-json"))
	}))
	defer server.Close()

	client := NewClient(Config{
		BaseURL: server.URL,
	})

	_, err := client.SearchCode(context.Background(), SearchParams{
		Query: "foo",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if _, ok := err.(*APIError); ok {
		t.Fatalf("expected non-APIError for decoding issue, got %T", err)
	}
}

func TestSearchCode_MissingQuery(t *testing.T) {
	client := NewClient(Config{})

	_, err := client.SearchCode(context.Background(), SearchParams{
		Query: "",
	})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "query is required") {
		t.Fatalf("unexpected error message: %v", err)
	}
}
