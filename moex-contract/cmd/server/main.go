package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"github.com/team/moex-contract/gen/moex/contract/v1/contractv1connect"
	"github.com/team/moex-contract/internal/config"
	"github.com/team/moex-contract/internal/handler"
	"github.com/team/moex-contract/internal/pipeline"
	"github.com/team/moex-contract/internal/session"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("ошибка загрузки конфигурации", "err", err)
		os.Exit(1)
	}

	store := session.NewStore(cfg.Session.TTL, cfg.Session.CleanupInterval)
	defer store.Close()

	proc := pipeline.NewPipeline(cfg, store)

	h := handler.NewContractHandler(proc, store)

	mux := http.NewServeMux()
	path, httpHandler := contractv1connect.NewContractProcessorHandler(h,
		connect.WithReadMaxBytes(cfg.Server.MaxReceiveMessageSize),
	)
	mux.Handle(path, httpHandler)

	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		fs := http.FileServer(http.Dir(staticDir))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.ServeFile(w, r, filepath.Join(staticDir, "live.html"))
				return
			}
			fs.ServeHTTP(w, r)
		})
		slog.Info("раздача статики фронта включена (/ → live.html)", "dir", staticDir)
	}

	srv := &http.Server{
		Addr:         cfg.Server.Addr(),
		Handler:      h2c.NewHandler(mux, &http2.Server{}),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("сервер запущен", "addr", cfg.Server.Addr())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		slog.Error("ошибка сервера", "err", err)
		store.Close()
		os.Exit(1)
	case sig := <-quit:
		slog.Info("получен сигнал завершения", "signal", sig)
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("ошибка graceful shutdown", "err", err)
		store.Close()
		os.Exit(1)
	}

	slog.Info("сервер успешно остановлен")
}