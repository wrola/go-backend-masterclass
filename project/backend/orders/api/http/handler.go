package http

import (
	"context"

	"eats/backend/common"
)

type Handler struct{}

func NewHandler() Handler {
	return Handler{}
}

func (h Handler) RegisterCustomer(_ context.Context, _ RegisterCustomerRequestObject) (RegisterCustomerResponseObject, error) {
	return RegisterCustomer201JSONResponse{
		CustomerUuid: common.NewUUIDv7(),
	}, nil
}

func Register(ctx context.Context, e common.EchoRouter, handler Handler) error {
	RegisterHandlers(e, NewStrictHandler(handler, nil))
	return nil
}
