package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/iamkp/github-search-service/internal/logger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func init() {
	logger.Init()
}

func TestLoggingUnaryInterceptor_Success(t *testing.T) {
	ctx := context.Background()
	req := struct{ Name string }{Name: "test"}
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	handler := func(ctx context.Context, r interface{}) (interface{}, error) {
		time.Sleep(5 * time.Millisecond)
		return "ok", nil
	}

	resp, err := loggingUnaryInterceptor(ctx, req, info, handler)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if resp != "ok" {
		t.Fatalf("expected response 'ok', got %v", resp)
	}
}

func TestLoggingUnaryInterceptor_Error(t *testing.T) {
	ctx := context.Background()
	req := 123
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/ErrorMethod",
	}

	handlerErr := errors.New("handler failed")
	handler := func(ctx context.Context, r interface{}) (interface{}, error) {
		return nil, handlerErr
	}

	resp, err := loggingUnaryInterceptor(ctx, req, info, handler)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if resp != nil {
		t.Fatalf("expected nil response, got %v", resp)
	}
	if !errors.Is(err, handlerErr) {
		t.Fatalf("expected propagated handler error, got %v", err)
	}
}

func TestRecoveryUnaryInterceptor_RecoversFromPanic(t *testing.T) {
	ctx := context.Background()
	req := "panic-request"
	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/PanicMethod",
	}

	handler := func(ctx context.Context, r interface{}) (interface{}, error) {
		panic("boom")
	}

	resp, err := recoveryUnaryInterceptor(ctx, req, info, handler)
	if resp != nil {
		t.Fatalf("expected nil response on panic, got %v", resp)
	}

	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatalf("expected status error, got %T", err)
	}

	if st.Code() != codes.Internal {
		t.Fatalf("expected Internal code, got %v", st.Code())
	}
	if st.Message() != "internal server error" {
		t.Fatalf("unexpected status message: %s", st.Message())
	}
}
