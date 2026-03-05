package handle_new_delivery_book

import (
	"context"

	"github.com/not-for-prod/observer/tracer/prospan"
)

type Command struct{}

type Result struct{}

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

func (h *Handler) Execute(ctx context.Context, cmd Command) (Result, error) {
	ctx, span := prospan.Start(ctx)
	defer span.End()

	return Result{}, nil
}
