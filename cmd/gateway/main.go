package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	usersv1 "desafio-api/gen/proto/users/v1"
	moviesv1 "desafio-api/gen/proto/movies/v1"
	gwauth "desafio-api/internal/gateway/auth"
	"desafio-api/internal/gateway/httpapi"
)

func main() {
	lvl := slog.LevelInfo
	if os.Getenv("LOG_DEBUG") == "1" {
		lvl = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	httpAddr := getenv("HTTP_ADDR", ":8080")
	usersAddr := getenv("USERS_GRPC_DIAL", "users:50051")
	moviesAddr := getenv("MOVIES_GRPC_DIAL", "movies:50052")
	jwtSecret := getenv("JWT_SECRET", "dev-insecure-change-me")

	usersConn, err := grpc.NewClient(usersAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("dial users", "addr", usersAddr, "err", err)
		os.Exit(1)
	}
	defer usersConn.Close()

	moviesConn, err := grpc.NewClient(moviesAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("dial movies", "addr", moviesAddr, "err", err)
		os.Exit(1)
	}
	defer moviesConn.Close()

	deps := httpapi.RouterDeps{
		Users: usersv1.NewUsersServiceClient(usersConn),
		Movies: httpapi.MoviesClients{
			Command: moviesv1.NewMoviesCommandServiceClient(moviesConn),
			Query:   moviesv1.NewMoviesQueryServiceClient(moviesConn),
		},
		JWT: gwauth.NewTokenIssuer(jwtSecret, 24*time.Hour),
	}

	r := httpapi.NewRouter(deps)

	srv := &http.Server{
		Addr:              httpAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	slog.Info("gateway http listening", "addr", httpAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("http serve", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
