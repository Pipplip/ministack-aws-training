package records

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type memoryStore struct {
	items map[string]map[string]types.AttributeValue
}

func newMemoryStore() *memoryStore {
	return &memoryStore{items: make(map[string]map[string]types.AttributeValue)}
}

func (s *memoryStore) GetItem(_ context.Context, input *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	id := input.Key["id"].(*types.AttributeValueMemberS).Value
	item, ok := s.items[id]
	if !ok {
		return &dynamodb.GetItemOutput{}, nil
	}
	return &dynamodb.GetItemOutput{Item: item}, nil
}

func (s *memoryStore) PutItem(_ context.Context, input *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	id := input.Item["id"].(*types.AttributeValueMemberS).Value
	if _, exists := s.items[id]; exists {
		return nil, &types.ConditionalCheckFailedException{}
	}
	s.items[id] = input.Item
	return &dynamodb.PutItemOutput{}, nil
}

func TestCreateAndGetRecord(t *testing.T) {
	store := newMemoryStore()
	handler := NewHandler(store, "records")
	handler.now = func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }

	created, err := handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
		RouteKey: "POST /records",
		Body:     `{"id":"r-1","value":"hello"}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.StatusCode != 201 {
		t.Fatalf("create status = %d, want 201", created.StatusCode)
	}

	var want Record
	if err := json.Unmarshal([]byte(created.Body), &want); err != nil {
		t.Fatal(err)
	}
	if want.ID != "r-1" || want.Value != "hello" || want.CreatedAt == "" {
		t.Fatalf("created record = %#v", want)
	}

	got, err := handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
		RouteKey:       "GET /records/{id}",
		PathParameters: map[string]string{"id": "r-1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.StatusCode != 200 || got.Body != created.Body {
		t.Fatalf("get response = (%d, %s), want created response (%d, %s)", got.StatusCode, got.Body, created.StatusCode, created.Body)
	}
}

func TestCreateValidationAndConflict(t *testing.T) {
	handler := NewHandler(newMemoryStore(), "records")
	base := events.APIGatewayV2HTTPRequest{RouteKey: "POST /records"}

	for _, body := range []string{
		`not-json`,
		`{"id":"","value":"hello"}`,
		`{"id":"r-1","value":"hello","unexpected":true}`,
		`{"id":"r-1","value":"hello"} {}`,
	} {
		t.Run(body, func(t *testing.T) {
			request := base
			request.Body = body
			response, err := handler.Handle(context.Background(), request)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != 400 {
				t.Fatalf("status = %d, want 400", response.StatusCode)
			}
		})
	}

	request := base
	request.Body = `{"id":"r-1","value":"hello"}`
	if response, err := handler.Handle(context.Background(), request); err != nil || response.StatusCode != 201 {
		t.Fatalf("first create = (%v, %d), want success", err, response.StatusCode)
	}
	if response, err := handler.Handle(context.Background(), request); err != nil || response.StatusCode != 409 {
		t.Fatalf("duplicate create = (%v, %d), want conflict", err, response.StatusCode)
	}
}

func TestGetMissingAndUnknownRoute(t *testing.T) {
	handler := NewHandler(newMemoryStore(), "records")

	response, err := handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{
		RouteKey:       "GET /records/{id}",
		PathParameters: map[string]string{"id": "missing"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 404 {
		t.Fatalf("missing record status = %d, want 404", response.StatusCode)
	}

	response, err = handler.Handle(context.Background(), events.APIGatewayV2HTTPRequest{RouteKey: "DELETE /records/{id}"})
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != 404 {
		t.Fatalf("unknown route status = %d, want 404", response.StatusCode)
	}
}
