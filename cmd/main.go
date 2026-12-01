package main

import (
	"codeproccessor/config"
	_ "codeproccessor/docs"
	"codeproccessor/repository/ram"
	"codeproccessor/server"
	"codeproccessor/service"
	"codeproccessor/session"
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// @title CodeProcessor API
// @version 1.0
// @description API for user authentication and asynchronous code processing.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Provide the session token in the format Bearer {token}.
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	mux := http.NewServeMux()
	taskRepo := ram.NewTaskRepository()
	userRepo := ram.NewUserRepository()
	sessions := session.NewManager(
		ram.NewMemoryProvider(),
		config.GCInterval,
		config.MaxLifetime,
	)

	userService := service.NewUserService(userRepo, ctx)
	taskService := service.NewTaskService(taskRepo, ctx)
	handlers := server.NewHandlers(taskService, userService, sessions)

	mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)
	handlers.RegisterRoutes(mux)

	addr := ":8000"
	server := &http.Server{Addr: addr, Handler: mux}

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening addr", "addr", addr)
		errc <- server.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	slog.Info("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
