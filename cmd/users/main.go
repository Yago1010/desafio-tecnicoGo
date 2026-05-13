package main

import (
	"context"
	"database/sql"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	grpclib "google.golang.org/grpc"

	usersv1 "desafio-api/gen/proto/users/v1"
	usergrpc "desafio-api/internal/users/adapters/grpc"
	"desafio-api/internal/users/adapters/mysql"
	"desafio-api/internal/users/application"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	lvl := slog.LevelInfo
	if os.Getenv("LOG_DEBUG") == "1" {
		lvl = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	dsn := getenv("USERS_MYSQL_DSN", "root:root@tcp(mysql:3306)/desafio?parseTime=true&multiStatements=true")
	addr := getenv("USERS_GRPC_ADDR", ":50051")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		slog.Error("mysql open", "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		slog.Error("mysql ping", "err", err)
		os.Exit(1)
	}
	ctx := context.Background()
	if err := mysql.Migrate(ctx, db); err != nil {
		slog.Error("migrate", "err", err)
		os.Exit(1)
	}

	repo := mysql.NewUserRepository(db)
	svc := application.NewUserService(repo)
	srv := grpclib.NewServer()
	usersv1.RegisterUsersServiceServer(srv, usergrpc.NewUsersServer(svc))

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("listen", "addr", addr, "err", err)
		os.Exit(1)
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		slog.Info("shutting down grpc")
		srv.GracefulStop()
	}()

	slog.Info("users grpc listening", "addr", addr)
	if err := srv.Serve(lis); err != nil {
		slog.Error("serve", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	return v
}
