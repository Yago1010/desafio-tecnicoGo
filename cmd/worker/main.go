package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	url := getenv("RABBITMQ_URL", "amqp://guest:guest@rabbitmq:5672/")
	queue := getenv("RABBITMQ_QUEUE", "movies.events")
	exchange := getenv("RABBITMQ_EXCHANGE", "movies")

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	conn, err := amqp.Dial(url)
	if err != nil {
		slog.Error("connect", "err", err)
		os.Exit(1)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		slog.Error("channel", "err", err)
		os.Exit(1)
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		slog.Error("exchange", "err", err)
		os.Exit(1)
	}

	q, err := ch.QueueDeclare(queue, true, false, false, false, nil)
	if err != nil {
		slog.Error("queue", "err", err)
		os.Exit(1)
	}

	if err := ch.QueueBind(q.Name, "#", exchange, false, nil); err != nil {
		slog.Error("bind", "err", err)
		os.Exit(1)
	}

	msgs, err := ch.Consume(q.Name, "movie-worker", true, false, false, false, nil)
	if err != nil {
		slog.Error("consume", "err", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	slog.Info("worker consuming", "queue", q.Name, "exchange", exchange)

	for {
		select {
		case <-ctx.Done():
			slog.Info("worker stopping")
			return
		case d, ok := <-msgs:
			if !ok {
				slog.Warn("delivery channel closed")
				return
			}
			slog.Info("event", "routingKey", d.RoutingKey, "body", string(d.Body))
		}
	}
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
