package errors

import (
	"github.com/iamkp/github-search-service/internal/github"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func MapToGRPC(err error) error {
	if err == nil {
		return nil
	}

	if apiErr, ok := err.(*github.APIError); ok {
		switch apiErr.StatusCode {
		case 400:
			return status.Error(codes.InvalidArgument, apiErr.Message)
		case 401:
			return status.Error(codes.Unauthenticated, apiErr.Message)
		case 403:
			return status.Error(codes.PermissionDenied, apiErr.Message)
		case 404:
			return status.Error(codes.NotFound, apiErr.Message)
		case 409:
			return status.Error(codes.Aborted, apiErr.Message)
		case 422:
			return status.Error(codes.FailedPrecondition, apiErr.Message)
		default:
			return status.Error(codes.Unavailable, apiErr.Message)
		}
	}

	return status.Error(codes.Internal, err.Error())
}
