package library

import (
	handle_new_delivery_book "firestarter/internal/application/service/library/handle-new-delivery-book"
	book_repository "firestarter/internal/infrastructure/repository/book-repository"
	library_repository "firestarter/internal/infrastructure/repository/library-repository"
	supplystore_repository "firestarter/internal/infrastructure/repository/supplystore-repository"

	"github.com/avito-tech/go-transaction-manager/trm/manager"
)

type Registry struct {
	handleNewDeliveryBook *handle_new_delivery_book.Service
}

func New(
	bookRepo *book_repository.Implementation,
	libraryRepos *library_repository.Implementation,
	supplyRepo *supplystore_repository.Implementation,
	txManager *manager.Manager,
) *Registry {
	return &Registry{
		handleNewDeliveryBook: handle_new_delivery_book.New(bookRepo, supplyRepo, libraryRepos, txManager),
	}
}
