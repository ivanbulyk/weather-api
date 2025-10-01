package app

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ivanbulyk/weather-api/internal/config"
	"github.com/ivanbulyk/weather-api/internal/http_app"
	"github.com/ivanbulyk/weather-api/internal/http_app/handlers"
	"github.com/ivanbulyk/weather-api/internal/logging"
	"github.com/ivanbulyk/weather-api/internal/service"
	"golang.org/x/sync/errgroup"
)

const (
	_shutdownPeriod      = 15 * time.Second
	_shutdownHardPeriod  = 3 * time.Second
	_readinessDrainDelay = 5 * time.Second
)

type App struct {
	HTTPApp *http_app.App
}

// New returns an App instance.
func New(log *slog.Logger, httpServer *http.Server) *App {

	httpApp := http_app.New(log, httpServer)
	return &App{
		HTTPApp: httpApp,
	}
}

// MustRun is wrapper around run() and it panics if any error occurs.
func MustRun() {
	if err := run(); err != nil {
		panic(err)
	}
}

// Run runs App instance.
func run() error {

	// Setup signal context
	rootCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg := &config.ServerAppConfig{}
	cfg.LoadFromEnv()
	log := logging.SetupLogger(cfg.LogLevel)

	// Initialize dependencies
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
	}
	weatherService := service.NewWeatherService(httpClient)
	weatherHandler := handlers.NewWeatherHandler(weatherService)

	mux := http.NewServeMux()

	// Set up handlers
	SetUpHandlers(mux, weatherHandler)

	// Ensure in-flight requests aren't canceled immediately on SIGTERM
	ongoingCtx, stopOngoingGracefully := context.WithCancel(context.Background())

	server := &http.Server{
		Addr: cfg.Host + ":" + cfg.Port,
		BaseContext: func(_ net.Listener) context.Context {
			return ongoingCtx
		},
		Handler: mux,
	}

	application := New(log, server)

	g, ctx := errgroup.WithContext(ongoingCtx)

	g.Go(func() error {
		log.Info("Server starting ..")
		application.HTTPApp.MustRun()
		return ctx.Err()
	})

	// Wait for a signal
	<-rootCtx.Done()
	stop()
	weatherHandler.IsShuttingDown.Store(true)
	log.Info("Received shutdown signal, shutting down..")

	// Give time for readiness check to propagate
	time.Sleep(_readinessDrainDelay)
	log.Info("Readiness check propagated, now waiting for ongoing requests to finish.")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), _shutdownPeriod)
	defer cancel()
	err := application.HTTPApp.Stop(shutdownCtx)
	stopOngoingGracefully()
	if err != nil {
		log.Error("failed to wait for ongoing requests to finish, waiting for forced cancellation.", logging.Err(err))
		time.Sleep(_shutdownHardPeriod)
	}

	log.Info("Server shut down gracefully.")

	// wait for shutdown
	if errWait := g.Wait(); errWait != nil {
		log.Error("Error during shutdown: ", logging.Err(errWait))
		os.Exit(1)
	}
	return nil
}

func SetUpHandlers(mux *http.ServeMux, weatherHandler *handlers.WeatherHandler) {

	mux.HandleFunc("/weather", weatherHandler.GetWeather)
	mux.HandleFunc("/health", handlers.HealthCheck)
	mux.HandleFunc("/ready", weatherHandler.ReadinessHandler)

}
