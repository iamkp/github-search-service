package app

import (
	"context"
	"time"

	"github.com/iamkp/github-search-service/internal/logger"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

func loggingUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp interface{}, err error) {
	start := time.Now()

	resp, err = handler(ctx, req)
	duration := time.Since(start)

	var requestID, userAgent, remoteIP string

	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if vals := md.Get("x-request-id"); len(vals) > 0 {
			requestID = vals[0]
		}
		if vals := md.Get("user-agent"); len(vals) > 0 {
			userAgent = vals[0]
		}
	}

	if p, ok := peer.FromContext(ctx); ok && p.Addr != nil {
		remoteIP = p.Addr.String()
	}

	code := status.Code(err)

	fields := []zap.Field{
		zap.String("method", info.FullMethod),
		zap.Duration("duration", duration),
		zap.String("code", code.String()),
	}

	if requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}
	if userAgent != "" {
		fields = append(fields, zap.String("user_agent", userAgent))
	}
	if remoteIP != "" {
		fields = append(fields, zap.String("remote_ip", remoteIP))
	}

	if err != nil {
		logger.Logger().Error("grpc_request",
			append(fields, zap.Error(err))...,
		)
	} else {
		logger.Logger().Info("grpc_request", fields...)
	}

	return resp, err
}

func recoveryUnaryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			logger.Logger().Error("panic_recovered",
				zap.String("method", info.FullMethod),
				zap.Any("panic", r),
				zap.Stack("stack"),
			)
			err = status.Error(codes.Internal, "internal server error")
		}
	}()
	return handler(ctx, req)
}
