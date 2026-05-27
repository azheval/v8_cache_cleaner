package app

import (
	"net/http"

	"v8_cache_cleaner/internal/config"
	"v8_cache_cleaner/internal/service/discovery"
	"v8_cache_cleaner/internal/web"
)

type App struct {
	addr    string
	handler http.Handler
}

func New() *App {
	discoverySvc := discovery.New()
	handler, err := web.NewHandler(discoverySvc)
	if err != nil {
		panic(err)
	}

	return &App{
		addr:    config.Addr(),
		handler: handler.Routes(),
	}
}

func (a *App) Addr() string {
	return a.addr
}

func (a *App) Handler() http.Handler {
	return a.handler
}
