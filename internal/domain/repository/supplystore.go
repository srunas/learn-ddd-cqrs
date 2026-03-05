package repository

import (
	"context"

	"firestarter/internal/domain/entity/book"
)

////go:generate moq -out supplystore_moq.go . Supplystore
//go:generate implgen --src supplystore.go --interface-name Supplystore --mod-relative --dst internal/infrastructure/repository --impl-package supplystore_repository

type Supplystore interface {
	OrderShelve(ctx context.Context, shelf *book.Shelf) error
}
