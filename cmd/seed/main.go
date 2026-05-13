package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	dynamoadapter "desafio-api/internal/movies/adapters/dynamodb"
)

func main() {
	moviesPath := flag.String("movies", "/data/movies.json", "caminho para o JSON de filmes")
	table := flag.String("table", "movies", "nome da tabela DynamoDB")
	region := flag.String("region", getenv("AWS_REGION", "us-east-1"), "região AWS")
	endpoint := flag.String("endpoint", getenv("AWS_ENDPOINT_URL", ""), "endpoint customizado (DynamoDB Local)")
	flag.Parse()

	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(*region))
	if err != nil {
		slog.Error("aws config", "err", err)
		os.Exit(1)
	}
	client := dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
		if *endpoint != "" {
			o.BaseEndpoint = aws.String(*endpoint)
		}
	})
	if err := dynamoadapter.EnsureTable(ctx, client, *table); err != nil {
		slog.Error("ensure table", "err", err)
		os.Exit(1)
	}

	f, err := os.Open(*moviesPath)
	if err != nil {
		slog.Error("open movies file", "path", *moviesPath, "err", err)
		os.Exit(1)
	}
	defer f.Close()

	dec := json.NewDecoder(f)
	tok, err := dec.Token()
	if err != nil {
		slog.Error("json start", "err", err)
		os.Exit(1)
	}
	if d, ok := tok.(json.Delim); !ok || d != '[' {
		slog.Error("expected JSON array")
		os.Exit(1)
	}

	batch := make([]map[string]types.AttributeValue, 0, 25)
	var total int
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		_, err := client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
			RequestItems: map[string][]types.WriteRequest{
				*table: writeRequestsFrom(batch),
			},
		})
		batch = batch[:0]
		return err
	}

	for dec.More() {
		var row struct {
			ID    float64 `json:"id"`
			Title string  `json:"title"`
			Year  string  `json:"year"`
		}
		if err := dec.Decode(&row); err != nil {
			slog.Error("decode row", "err", err)
			os.Exit(1)
		}
		id := int64(row.ID)
		item := map[string]types.AttributeValue{
			"id":    &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", id)},
			"title": &types.AttributeValueMemberS{Value: row.Title},
			"year":  &types.AttributeValueMemberS{Value: row.Year},
		}
		batch = append(batch, item)
		total++
		if len(batch) == 25 {
			if err := flush(); err != nil {
				slog.Error("batch write", "err", err)
				os.Exit(1)
			}
			if total%5000 == 0 {
				slog.Info("progress", "written", total)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if err := flush(); err != nil {
		slog.Error("final flush", "err", err)
		os.Exit(1)
	}

	if endTok, err := dec.Token(); err != nil {
		slog.Error("json end", "err", err)
		os.Exit(1)
	} else if d, ok := endTok.(json.Delim); !ok || d != ']' {
		slog.Warn("unexpected json trailer", "token", endTok)
	}

	slog.Info("seed done", "movies", total, "table", *table)
}

func writeRequestsFrom(items []map[string]types.AttributeValue) []types.WriteRequest {
	out := make([]types.WriteRequest, 0, len(items))
	for _, it := range items {
		put := types.PutRequest{Item: it}
		out = append(out, types.WriteRequest{PutRequest: &put})
	}
	return out
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
