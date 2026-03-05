package main

import (
	"context"

	"firestarter/config"
	"firestarter/internal/application/service/library"
	library_service "firestarter/internal/application2/service/library-service"
	"firestarter/internal/domain/repository"
	"firestarter/internal/domain/service"
	book_repository "firestarter/internal/infrastructure/repository/book-repository"
	library_repository "firestarter/internal/infrastructure/repository/library-repository"
	supplystore_repository "firestarter/internal/infrastructure/repository/supplystore-repository"

	"github.com/not-for-prod/observer/logger"
	"github.com/not-for-prod/observer/logger/zap"
	"github.com/not-for-prod/observer/tracer"
	"go.uber.org/fx"
)

type fxLogger struct{}

func newFxLogger() *fxLogger {
	return &fxLogger{}
}

func (l *fxLogger) Printf(msg string, args ...any) {
	logger.Instance().Info(msg, args)
}

func main() {
	logger.SetLogger(zap.NewLogger())
	fx.New(
		fx.Logger(newFxLogger()),
		fx.Invoke(
			config.Instance,
			initLogger,
			initTracer,
			book_repository.NewImplementation,
			library_repository.NewImplementation,
			supplystore_repository.NewImplementation,
			// ex1
			library.New,
			// ex2
			fx.Annotate(book_repository.NewImplementation, fx.As(new(repository.Book))),
			fx.Annotate(library_service.NewImplementation, fx.As(new(service.Book))),
		),
	).Run()
}

func initLogger(lc fx.Lifecycle) {
	lc.Append(
		fx.Hook{
			OnStart: func(_ context.Context) error {
				return nil
			},
			OnStop: logger.Stop,
		},
	)
}

func initTracer(lc fx.Lifecycle) {
	tp := tracer.NewProvider(
		tracer.WithHost(config.Instance().Tempo.URL),
		tracer.WithServiceName(config.Instance().Tempo.ServiceName),
		tracer.WithServiceVersion(config.Instance().Tempo.ServiceVersion),
	)
	lc.Append(
		fx.Hook{
			OnStart: func(context.Context) error {
				return tp.Start(context.Background())
			},
			OnStop: func(ctx context.Context) error {
				return tp.Stop(ctx)
			},
		},
	)
}
