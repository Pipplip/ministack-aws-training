package records

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	maxRequestBytes = 16 * 1024
	maxIDLength     = 128
	maxValueLength  = 4096
)

type recordStore interface {
	GetItem(context.Context, *dynamodb.GetItemInput, ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(context.Context, *dynamodb.PutItemInput, ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
}

type Record struct {
	ID        string `json:"id"`
	Value     string `json:"value"`
	CreatedAt string `json:"createdAt"`
}

type createRecordRequest struct {
	ID    string `json:"id"`
	Value string `json:"value"`
}

type Handler struct {
	store     recordStore
	tableName string
	now       func() time.Time
}

func NewHandler(store recordStore, tableName string) *Handler {
	return &Handler{
		store:     store,
		tableName: tableName,
		now:       time.Now,
	}
}

func (h *Handler) Handle(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	switch request.RouteKey {
	case "POST /records":
		return h.create(ctx, request)
	case "GET /records/{id}":
		return h.get(ctx, request.PathParameters["id"])
	default:
		return jsonResponse(404, map[string]string{"message": "not found"})
	}
}

func (h *Handler) create(ctx context.Context, request events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	body := []byte(request.Body)
	if request.IsBase64Encoded {
		decoded, err := base64.StdEncoding.DecodeString(request.Body)
		if err != nil {
			return jsonResponse(400, map[string]string{"message": "invalid request body"})
		}
		body = decoded
	}
	if len(body) > maxRequestBytes {
		return jsonResponse(413, map[string]string{"message": "request body too large"})
	}

	var input createRecordRequest
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return jsonResponse(400, map[string]string{"message": "invalid request body"})
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return jsonResponse(400, map[string]string{"message": "invalid request body"})
	}
	if strings.TrimSpace(input.ID) == "" || len(input.ID) > maxIDLength ||
		strings.TrimSpace(input.Value) == "" || len(input.Value) > maxValueLength {
		return jsonResponse(400, map[string]string{"message": "id and value are required and must be within length limits"})
	}

	record := Record{
		ID:        input.ID,
		Value:     input.Value,
		CreatedAt: h.now().UTC().Format(time.RFC3339Nano),
	}
	_, err := h.store.PutItem(ctx, &dynamodb.PutItemInput{
		TableName:           aws.String(h.tableName),
		ConditionExpression: aws.String("attribute_not_exists(#id)"),
		ExpressionAttributeNames: map[string]string{
			"#id": "id",
		},
		Item: map[string]types.AttributeValue{
			"id":        &types.AttributeValueMemberS{Value: record.ID},
			"value":     &types.AttributeValueMemberS{Value: record.Value},
			"createdAt": &types.AttributeValueMemberS{Value: record.CreatedAt},
		},
	})
	if err != nil {
		var conditionalFailure *types.ConditionalCheckFailedException
		if errors.As(err, &conditionalFailure) {
			return jsonResponse(409, map[string]string{"message": "record already exists"})
		}
		slog.Error("create record", "error", err)
		return jsonResponse(500, map[string]string{"message": "internal server error"})
	}

	return jsonResponse(201, record)
}

func (h *Handler) get(ctx context.Context, id string) (events.APIGatewayV2HTTPResponse, error) {
	if strings.TrimSpace(id) == "" || len(id) > maxIDLength {
		return jsonResponse(400, map[string]string{"message": "invalid record id"})
	}

	output, err := h.store.GetItem(ctx, &dynamodb.GetItemInput{
		TableName:      aws.String(h.tableName),
		ConsistentRead: aws.Bool(true),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: id},
		},
	})
	if err != nil {
		slog.Error("get record", "error", err)
		return jsonResponse(500, map[string]string{"message": "internal server error"})
	}
	if len(output.Item) == 0 {
		return jsonResponse(404, map[string]string{"message": "record not found"})
	}

	record, err := recordFromItem(output.Item)
	if err != nil {
		slog.Error("decode stored record", "error", err)
		return jsonResponse(500, map[string]string{"message": "internal server error"})
	}
	return jsonResponse(200, record)
}

func recordFromItem(item map[string]types.AttributeValue) (Record, error) {
	record := Record{}
	for name, target := range map[string]*string{
		"id":        &record.ID,
		"value":     &record.Value,
		"createdAt": &record.CreatedAt,
	} {
		value, ok := item[name].(*types.AttributeValueMemberS)
		if !ok {
			return Record{}, fmt.Errorf("stored record field %q is missing or not a string", name)
		}
		*target = value.Value
	}
	return record, nil
}

func jsonResponse(status int, body any) (events.APIGatewayV2HTTPResponse, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, fmt.Errorf("encode response: %w", err)
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: status,
		Headers:    map[string]string{"content-type": "application/json"},
		Body:       string(encoded),
	}, nil
}
