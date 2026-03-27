package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nextssr/backend/handler"
	"nextssr/backend/middleware"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				return slog.String("time", a.Value.Time().Format("2006-01-02T15:04:05.000Z07:00"))
			case slog.LevelKey:
				return slog.String("level", strings.ToLower(a.Value.String()))
			case slog.MessageKey:
				return slog.String("message", a.Value.String())
			}
			return a
		},
	})))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	r := chi.NewRouter()
	r.Use(middleware.NewRequestLog())

	r.Get("/", handler.NewHealthCheck())
	r.Get("/user", handler.NewUser())
	r.Get("/now", handler.NewNow())
	r.Get("/information", handler.NewInformation())
	r.Get("/information/{id}", handler.NewInformationDetail())
	r.Get("/banner", handler.NewBanner())
	r.Get("/recommend", handler.NewRecommend())

	// Start the server in a separate goroutine
	s := &http.Server{
		Addr:    ":4000",
		Handler: r,
	}
	slog.Info("Server starting")
	go func() {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http.Server.ListenAndServe failed", slog.Any("error", err))
			stop()
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()

	// Gracefully shutdown the server with a timeout
	slog.Info("Server closing")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.Shutdown(ctx); err != nil {
		slog.Error("Failed to shut down server", "error", err)
	}
	slog.Info("Server closed")
}
