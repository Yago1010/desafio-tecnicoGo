package main

import (
	"context"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	grpclib "google.golang.org/grpc"

	moviesv1 "desafio-api/gen/proto/movies/v1"
	dynamoadapter "desafio-api/internal/movies/adapters/dynamodb"
	moviegrpc "desafio-api/internal/movies/adapters/grpc"
	"desafio-api/internal/movies/adapters/rabbitmq"
	"desafio-api/internal/movies/application/command"
	"desafio-api/internal/movies/application/query"
	"desafio-api/internal/movies/ports"
)

func main() {
	lvl := slog.LevelInfo
	if os.Getenv("LOG_DEBUG") == "1" {
		lvl = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})))

	ctx := context.Background()
	region := getenv("AWS_REGION", "us-east-1")
	endpoint := os.Getenv("AWS_ENDPOINT_URL")
	table := getenv("MOVIES_DYNAMODB_TABLE", "movies")
	addr := getenv("MOVIES_GRPC_ADDR", ":50052")
	rabbitURL := os.Getenv("RABBITMQ_URL")
	exchange := getenv("RABBITMQ_EXCHANGE", "movies")

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		slog.Error("aws config", "err", err)
		os.Exit(1)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
	})
	if err := dynamoadapter.EnsureTable(ctx, client, table); err != nil {
		slog.Error("ensure table", "err", err)
		os.Exit(1)
	}

	repo := dynamoadapter.NewMovieRepository(client, table)

	var pub ports.EventPublisher
	if rabbitURL == "" {
		pub = rabbitmq.Noop{}
		slog.Info("rabbitmq disabled; events not published")
	} else {
		p, err := rabbitmq.NewPublisher(rabbitURL, exchange)
		if err != nil {
			slog.Error("rabbitmq", "err", err)
			os.Exit(1)
		}
		defer p.Close()
		pub = p
	}

	cmdSvc := command.NewService(repo, pub)
	qrySvc := query.NewService(repo)

	srv := grpclib.NewServer()
	moviesv1.RegisterMoviesCommandServiceServer(srv, moviegrpc.NewCommandServer(cmdSvc))
	moviesv1.RegisterMoviesQueryServiceServer(srv, moviegrpc.NewQueryServer(qrySvc))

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

	slog.Info("movies grpc listening", "addr", addr, "table", table)
	if err := srv.Serve(lis); err != nil {
		slog.Error("serve", "err", err)
		os.Exit(1)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
