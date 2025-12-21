package app

import (
	"log/slog"
	"time"

	grpcapp "github.com/balatsanandrey25/ms_oauth/internal/app/grpc"
)

type App struct {
	GRPCSrv *grpcapp.App
}

func New(
	log *slog.Logger,
	grpcPort int,
	storagePath string,
	TokenTTL time.Duration,
) *App {
	// TODO: Инициализировать хранилище (Storage)
	// TODO: init auth service (auth)

	grpcApp := grpcapp.New(log, grpcPort)
	return &App{
		GRPCSrv: grpcApp,
	}
}
