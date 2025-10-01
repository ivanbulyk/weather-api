package http_app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/ivanbulyk/weather-api/internal/logging"
)

type App struct {
	log        *slog.Logger
	httpServer *http.Server
}

// New creates new http server app.
func New(log *slog.Logger, httpServer *http.Server) *App {

	return &App{
		log:        log,
		httpServer: httpServer,
	}
}

// MustRun runs HTTP server and panics if any error occurs.
func (a *App) MustRun() {
	if err := a.run(); err != nil {
		panic(err)
	}
}

// Run runs HTTP server.
func (a *App) run() error {
	const opLabel = "http_app.Run"

	a.log.Info("Server listening at ", slog.String("addr", a.httpServer.Addr))
	if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		a.log.Error("failed to run server: \n", logging.Err(err))
		return fmt.Errorf("%s: %w", opLabel, err)
	}

	return nil
}

// Stop stops HTTP server.
func (a *App) Stop(timeoutCtx context.Context) error {
	const opLabel = "http_app.Stop"

	a.log.With(slog.String("opLabel", opLabel)).
		Info("Server shutdown")

	err := a.httpServer.Shutdown(timeoutCtx)
	if err != nil {
		return err
	}
	return nil
}
