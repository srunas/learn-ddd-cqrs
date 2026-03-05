package library_repository

import (
	context "context"
	book "firestarter/internal/domain/entity/book"
)

func (i *Implementation) UpdateShelves(ctx context.Context, shelves []*book.Shelf) error {
	panic("implement me")
}
