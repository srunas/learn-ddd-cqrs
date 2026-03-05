package handle_new_delivery_book

import (
	"context"

	"firestarter/internal/domain/entity/book"

	"github.com/not-for-prod/observer/tracer/prospan"
)

// BookStore склад.
type BookStore interface {
	Place(ctx context.Context, books []*book.Book) error
}

type Library interface {
	ListShelves(ctx context.Context) ([]*book.Shelf, error)
	UpdateShelves(ctx context.Context, shelves []*book.Shelf) error
}

// SupplyStore магазин пренадлежностей.
type SupplyStore interface {
	OrderShelve(ctx context.Context, shelf *book.Shelf) error
}

type TxManager interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type Book struct {
	Title  string
	Author string
}

type Request struct {
	Books []*Book
}

type Response struct{}

type Service struct {
	bookStore   BookStore
	supplyStore SupplyStore
	library     Library
	txManager   TxManager
}

func New(
	bookStore BookStore,
	supplyStore SupplyStore,
	library Library,
	txManager TxManager,
) *Service {
	return &Service{
		bookStore:   bookStore,
		supplyStore: supplyStore,
		library:     library,
		txManager:   txManager,
	}
}

func (s *Service) Execute(ctx context.Context, cmd Request) (Response, error) {
	ctx, span := prospan.Start(ctx)
	defer span.End()

	books := make([]*book.Book, 0, len(cmd.Books))

	for _, rawBook := range cmd.Books {
		bookEntity := book.New(rawBook.Title, rawBook.Author)
		books = append(books, bookEntity)
	}

	err := s.txManager.Do(
		ctx, func(ctx context.Context) error {
			shelves, err := s.library.ListShelves(ctx) // With lock
			if err != nil {
				return err
			}

			leftover := make([]*book.Book, 0, len(books))

			for _, shelf := range shelves {
				for _, bookEntity := range books {
					err = shelf.AddBook(bookEntity)
					if err != nil {
						leftover = append(leftover, bookEntity)
					}
				}
			}

			err = s.bookStore.Place(ctx, leftover)
			if err != nil {
				return err
			}

			err = s.library.UpdateShelves(ctx, shelves)
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return Response{}, err
	}

	return Response{}, nil
}
