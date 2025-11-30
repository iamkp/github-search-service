package errors

import (
	"errors"
	"testing"

	"github.com/iamkp/github-search-service/internal/github"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapToGRPC_GithubAPIErrorStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantCode   codes.Code
	}{
		{"bad_request", 400, codes.InvalidArgument},
		{"unauthorized", 401, codes.Unauthenticated},
		{"forbidden", 403, codes.PermissionDenied},
		{"not_found", 404, codes.NotFound},
		{"conflict", 409, codes.Aborted},
		{"unprocessable", 422, codes.FailedPrecondition},
		{"other_unavailable", 500, codes.Unavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apiErr := &github.APIError{
				StatusCode: tt.statusCode,
				Message:    "test-msg",
			}

			err := MapToGRPC(apiErr)
			if err == nil {
				t.Fatalf("expected non-nil error")
			}

			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected status error, got %T", err)
			}

			if st.Code() != tt.wantCode {
				t.Fatalf("expected code %v, got %v", tt.wantCode, st.Code())
			}
		})
	}
}

func TestMapToGRPC_NonAPIError_Internal(t *testing.T) {
	err := MapToGRPC(errors.New("some error"))
	if err == nil {
		t.Fatalf("expected non-nil error")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected status error, got %T", err)
	}

	if st.Code() != codes.Internal {
		t.Fatalf("expected Internal, got %v", st.Code())
	}
}

func TestMapToGRPC_NilError(t *testing.T) {
	if got := MapToGRPC(nil); got != nil {
		t.Fatalf("expected nil for nil input, got %v", got)
	}
}
