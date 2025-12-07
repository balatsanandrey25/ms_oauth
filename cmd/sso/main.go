package main

import "github.com/balatsanandrey25/ms_oauth/internal/config"

func main() {
	// TODO: иницализировать объект конфига
	_ = config.MustLoad()
	// cfg := config.MustLoad()
	// TODO: Инициализация логгера(slog)
	// TODO: инициализировать приложение (app)
	// TODO: запустить gRPC-сервер приложения
}
