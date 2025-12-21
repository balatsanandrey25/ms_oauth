package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/balatsanandrey25/ms_oauth/internal/app"
	"github.com/balatsanandrey25/ms_oauth/internal/config"
	"github.com/balatsanandrey25/ms_oauth/internal/lib/logger/handlers/slogpretty"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	// иницализировать объект конфига
	cfg := config.MustLoad()
	// Инициализация логгера(slog)
	log := setupLogger(envLocal)
	// log.Info("start massage", cfg)
	// TODO: инициализировать приложение (app)
	application := app.New(
		log,
		cfg.GRPC.Port,
		cfg.StoragePath,
		cfg.TokenTTL,
	)
	// TODO: запустить gRPC-сервер приложения
	go application.GRPCSrv.MustRun()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	sing := <-stop
	log.Info("Stop application...", sing)
	application.GRPCSrv.Stop()
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}
	return log
}
func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)

}
