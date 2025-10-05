package main

import (
	"IndigoTestProject/config"
	grpcHandler "IndigoTestProject/internal/handler/grpc"
	httpHandler "IndigoTestProject/internal/handler/http"
	repo "IndigoTestProject/internal/repository"
	"IndigoTestProject/internal/server/grpc"
	httpServer "IndigoTestProject/internal/server/http"
	"IndigoTestProject/internal/service"
	"IndigoTestProject/pkg/database/postgres"
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.New("config.yml")
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	pg, err := postgres.New(cfg.PG.URL,
		postgres.MaxPoolSize(cfg.PG.PoolMax),
		postgres.ConnAttempts(cfg.PG.ConnAttempts))
	if err != nil {
		slog.Error("Can not create connect with pg", "error", err)
		return
	}
	defer pg.Close()

	r := repo.New(pg)

	srv := service.New(r, cfg)

	restHandler := httpHandler.New(srv)

	restServer := httpServer.New(restHandler)

	gRPCHandler := grpcHandler.New(srv)

	gRPCServer := grpc.New(gRPCHandler, ":5301")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Данный компонент эмулирует поступление данных из внешнего источника.
	// Он реализует функциональность продюсера, который создает пакеты данных и добавляет их в канал для дальнейшей обработки
	go srv.StartProducer(ctx)

	// Данный компонент отвечает за обработку данных из канала.
	// Он реализует функциональность потребителя, который получает пакеты данных, вычисляет максимальное значение и сохраняет результаты в БД.
	go srv.StartConsumers()

	// Запускает http сервис на порту 8080
	go restServer.Run()

	// Запускает gRPC сервис на порту 5301
	go gRPCServer.Run()

	<-quit
	slog.Info("Shutting down server...")

	cancel()                // остановка продюсера
	srv.CloseChannel()      // закрываем канал, чтобы консумеры вышли
	srv.WaitConsumersDone() // ждём, пока все консумеры отработают
}
