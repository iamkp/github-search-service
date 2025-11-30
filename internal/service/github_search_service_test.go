package service

import (
	"context"
	"errors"
	"testing"

	"github.com/iamkp/github-search-service/githubsearchpb"
	"github.com/iamkp/github-search-service/internal/github"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type fakeSearchClient struct {
	results    []github.SearchResult
	err        error
	lastParams *github.SearchParams
}

func (f *fakeSearchClient) SearchCode(ctx context.Context, params github.SearchParams) ([]github.SearchResult, error) {
	p := params
	f.lastParams = &p
	return f.results, f.err
}

func TestSearch_MissingSearchTerm(t *testing.T) {
	s := NewGithubSearchServiceServer(&fakeSearchClient{})

	req := &githubsearchpb.SearchRequest{
		SearchTerm: "",
		User:       "",
	}

	_, err := s.Search(context.Background(), req)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T", err)
	}

	if st.Code() != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %v", st.Code())
	}
}

func TestSearch_WithoutUser(t *testing.T) {
	fakeClient := &fakeSearchClient{
		results: []github.SearchResult{
			{FileURL: "https://example.com/file1", RepoFullName: "owner/repo1"},
		},
	}
	s := NewGithubSearchServiceServer(fakeClient)

	req := &githubsearchpb.SearchRequest{
		SearchTerm: "language:go grpc",
	}

	resp, err := s.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if fakeClient.lastParams == nil {
		t.Fatalf("expected SearchClient to be called")
	}

	if fakeClient.lastParams.Query != "language:go grpc" {
		t.Fatalf("expected query %q, got %q", "language:go grpc", fakeClient.lastParams.Query)
	}

	if fakeClient.lastParams.PerPage != 20 {
		t.Fatalf("expected PerPage=20, got %d", fakeClient.lastParams.PerPage)
	}
	if fakeClient.lastParams.Page != 1 {
		t.Fatalf("expected Page=1, got %d", fakeClient.lastParams.Page)
	}

	if len(resp.Results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(resp.Results))
	}

	if resp.Results[0].GetFileUrl() != "https://example.com/file1" {
		t.Errorf("unexpected file_url: %s", resp.Results[0].GetFileUrl())
	}
	if resp.Results[0].GetRepo() != "owner/repo1" {
		t.Errorf("unexpected repo: %s", resp.Results[0].GetRepo())
	}
}

func TestSearch_WithUser(t *testing.T) {
	fakeClient := &fakeSearchClient{
		results: []github.SearchResult{},
	}
	s := NewGithubSearchServiceServer(fakeClient)

	req := &githubsearchpb.SearchRequest{
		SearchTerm: "foo",
		User:       "bar",
	}

	_, err := s.Search(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if fakeClient.lastParams == nil {
		t.Fatalf("expected SearchClient to be called")
	}

	expectedQuery := "foo user:bar"
	if fakeClient.lastParams.Query != expectedQuery {
		t.Fatalf("expected query %q, got %q", expectedQuery, fakeClient.lastParams.Query)
	}
}

func TestSearch_ClientError_MapsToInternal(t *testing.T) {
	fakeClient := &fakeSearchClient{
		err: errors.New("some backend failure"),
	}
	s := NewGithubSearchServiceServer(fakeClient)

	req := &githubsearchpb.SearchRequest{
		SearchTerm: "foo",
		User:       "",
	}

	_, err := s.Search(context.Background(), req)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected gRPC status error, got %T", err)
	}

	if st.Code() != codes.Internal {
		t.Fatalf("expected Internal, got %v", st.Code())
	}
}
