package bootstrap

import (
	"fmt"

	amqpadapter "github.com/Ilja-R/library-notification-service/internal/adapter/driving/amqp"
	"github.com/Ilja-R/library-notification-service/internal/config"
	"github.com/Ilja-R/library-notification-service/internal/usecase"
)

func initLayers(cfg config.Config) *App {
	teardown := make([]func(), 0)
	//log := logger.New(cfg.LogLevel, config.ServiceLabel, zap.WithCaller(true))

	uc := usecase.New(cfg)

	//httpSrv := initHTTPService(&cfg, uc)
	amqpConn, amqpCh := amqpadapter.InitAMQPConsumer(cfg.AMQPURL)

	teardown = append(teardown,
		func() {
			err := amqpCh.Close()
			if err != nil {
				fmt.Printf("Error closing AMQP consumer: %s\n", err)
				return
			}
		},
	)

	teardown = append(teardown,
		func() {
			err := amqpConn.Close()
			if err != nil {
				fmt.Printf("Error closing AMQP consumer: %s\n", err)
				return
			}
		},
	)

	libraryEventsQueue, err := amqpadapter.InitLibraryEventsQueue(amqpCh)
	if err != nil {
		fmt.Printf("Error initializing library events queue: %s\n", err)
		return nil
	}

	authQueue, err := amqpadapter.InitAuthQueue(amqpCh)
	if err != nil {
		fmt.Printf("Error initializing auth queue: %s\n", err)
		return nil
	}

	amqpConsumer := amqpadapter.NewConsumersAMQP(libraryEventsQueue, authQueue, uc, amqpCh)

	return &App{
		cfg:          cfg,
		amqpConsumer: amqpConsumer,
		teardown:     teardown,
	}
}
