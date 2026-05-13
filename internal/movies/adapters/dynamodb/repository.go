package dynamodb

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"desafio-api/internal/movies/domain"
	"desafio-api/internal/movies/ports"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type MovieRepository struct {
	client    *dynamodb.Client
	tableName string
}

func NewMovieRepository(client *dynamodb.Client, table string) ports.MovieRepository {
	return &MovieRepository{client: client, tableName: table}
}

func EnsureTable(ctx context.Context, client *dynamodb.Client, table string) error {
	_, err := client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(table)})
	if err == nil {
		return nil
	}
	var rnfe *types.ResourceNotFoundException
	if !errors.As(err, &rnfe) {
		return err
	}
	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(table),
		AttributeDefinitions: []types.AttributeDefinition{
			{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeN},
		},
		KeySchema: []types.KeySchemaElement{
			{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
		},
		BillingMode: types.BillingModePayPerRequest,
	})
	return err
}

func (r *MovieRepository) Create(ctx context.Context, m domain.Movie) error {
	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item: map[string]types.AttributeValue{
			"id":    &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", m.ID)},
			"title": &types.AttributeValueMemberS{Value: m.Title},
			"year":  &types.AttributeValueMemberS{Value: m.Year},
		},
		ConditionExpression: aws.String("attribute_not_exists(id)"),
	})
	return err
}

func (r *MovieRepository) Update(ctx context.Context, m domain.Movie) error {
	_, err := r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item: map[string]types.AttributeValue{
			"id":    &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", m.ID)},
			"title": &types.AttributeValueMemberS{Value: m.Title},
			"year":  &types.AttributeValueMemberS{Value: m.Year},
		},
	})
	return err
}

func (r *MovieRepository) Delete(ctx context.Context, id int64) error {
	_, err := r.client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", id)},
		},
	})
	return err
}

func (r *MovieRepository) Get(ctx context.Context, id int64) (*domain.Movie, error) {
	out, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", id)},
		},
		ConsistentRead: aws.Bool(true),
	})
	if err != nil {
		return nil, err
	}
	if out.Item == nil {
		return nil, domain.ErrMovieNotFound
	}
	return itemToMovie(out.Item)
}

func (r *MovieRepository) Scan(ctx context.Context, limit int32, pageToken string) ([]domain.Movie, string, error) {
	in := &dynamodb.ScanInput{
		TableName: aws.String(r.tableName),
		Limit:     aws.Int32(limit),
	}
	if lek, err := decodeToken(pageToken); err != nil {
		return nil, "", err
	} else if lek != nil {
		in.ExclusiveStartKey = lek
	}
	out, err := r.client.Scan(ctx, in)
	if err != nil {
		return nil, "", err
	}
	items := make([]domain.Movie, 0, len(out.Items))
	for _, it := range out.Items {
		m, err := itemToMovie(it)
		if err != nil {
			return nil, "", err
		}
		items = append(items, *m)
	}
	next := ""
	if out.LastEvaluatedKey != nil {
		next = encodeToken(out.LastEvaluatedKey)
	}
	return items, next, nil
}

func itemToMovie(item map[string]types.AttributeValue) (*domain.Movie, error) {
	idv, ok := item["id"].(*types.AttributeValueMemberN)
	if !ok {
		return nil, fmt.Errorf("missing id")
	}
	id, err := strconv.ParseInt(idv.Value, 10, 64)
	if err != nil {
		return nil, err
	}
	title := ""
	if t, ok := item["title"].(*types.AttributeValueMemberS); ok {
		title = t.Value
	}
	year := ""
	if y, ok := item["year"].(*types.AttributeValueMemberS); ok {
		year = y.Value
	}
	return &domain.Movie{ID: id, Title: title, Year: year}, nil
}

func decodeToken(tok string) (map[string]types.AttributeValue, error) {
	if tok == "" {
		return nil, nil
	}
	var id int64
	if _, err := fmt.Sscanf(tok, "id:%d", &id); err != nil {
		return nil, fmt.Errorf("invalid page token")
	}
	return map[string]types.AttributeValue{
		"id": &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", id)},
	}, nil
}

func encodeToken(lek map[string]types.AttributeValue) string {
	if n, ok := lek["id"].(*types.AttributeValueMemberN); ok {
		var id int64
		_, err := fmt.Sscanf(n.Value, "%d", &id)
		if err == nil {
			return fmt.Sprintf("id:%d", id)
		}
	}
	return ""
}
