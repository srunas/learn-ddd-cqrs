package library_repository

import (
	context "context"
	book "firestarter/internal/domain/entity/book"
)

func (i *Implementation) ListShelves(ctx context.Context) ([]*book.Shelf, error) {
	panic("implement me")
}
