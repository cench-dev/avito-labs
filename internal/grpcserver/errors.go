package grpcserver

import (
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	tripDomain "github.com/cench-dev/avito-labs/internal/domain/trip"
)

func mapError(err error) error {
	switch {
	case errors.Is(err, tripDomain.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, tripDomain.ErrAlreadyCompleted):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, tripDomain.ErrDriverBusy):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
