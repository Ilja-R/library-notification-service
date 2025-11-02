package bootstrap

import (
	"context"
	"net/http"

	amqpadapter "github.com/Ilja-R/library-notification-service/internal/adapter/driving/amqp"
	"github.com/Ilja-R/library-notification-service/internal/config"
)

// const gracefulDeadline = 5 * time.Second

type App struct {
	cfg          config.Config
	rest         *http.Server
	amqpConsumer *amqpadapter.ConsumersAMQP
	teardown     []func()
}

func New(cfg config.Config) *App {
	app := initLayers(cfg)

	return app
}

func (app *App) Run(ctx context.Context) {
	app.amqpConsumer.Run()

	//go func() {
	//	if err := app.rest.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
	//		panic(err)
	//	}
	//}()

	<-ctx.Done()

	for i := range app.teardown {
		app.teardown[i]()
	}
}

func (app *App) HTTPHandler() http.Handler {
	return app.rest.Handler
}
