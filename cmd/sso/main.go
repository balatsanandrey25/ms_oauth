package main

import (
	"fmt"

	"github.com/balatsanandrey25/ms_oauth/internal/config"
)

func main() {
	// TODO: иницализировать объект конфига
	cfg := config.MustLoad()
	fmt.Println(cfg)
	// cfg := config.MustLoad()
	// TODO: Инициализация логгера(slog)
	// TODO: инициализировать приложение (app)
	// TODO: запустить gRPC-сервер приложения
}
