package nof1api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientAccountTotals(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/account-totals" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if marker := r.URL.Query().Get("lastHourlyMarker"); marker != "10" {
			t.Fatalf("expected marker 10, got %s", marker)
		}
		resp := Response{
			AccountTotals:        []AccountTotal{{ModelID: "alpha"}},
			LastHourlyMarkerRead: 11,
			ServerTime:           1,
		}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	resp, err := client.AccountTotals(context.Background(), WithLastMarker(10))
	if err != nil {
		t.Fatalf("AccountTotals returned error: %v", err)
	}
	if len(resp.AccountTotals) != 1 {
		t.Fatalf("expected 1 account, got %d", len(resp.AccountTotals))
	}
	if resp.LastHourlyMarkerRead != 11 {
		t.Fatalf("unexpected marker %d", resp.LastHourlyMarkerRead)
	}
}

func TestClientAccountTotalsByModel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := Response{
			AccountTotals: []AccountTotal{
				{ModelID: "alpha"},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	account, err := client.AccountTotalsByModel(context.Background(), "alpha")
	if err != nil {
		t.Fatalf("AccountTotalsByModel error: %v", err)
	}
	if account.ModelID != "alpha" {
		t.Fatalf("unexpected model %s", account.ModelID)
	}

	_, err = client.AccountTotalsByModel(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error for missing model")
	}
	if err != ErrModelNotFound {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestClientTrades(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/trades" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("model_id"); got != "gpt-5" {
			t.Fatalf("expected model query, got %s", got)
		}
		if got := r.URL.Query().Get("limit"); got != "5" {
			t.Fatalf("expected limit 5, got %s", got)
		}
		resp := TradesResponse{Trades: []Trade{{ID: "trade-1", ModelID: "gpt-5"}}}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	resp, err := client.Trades(context.Background(), WithTradeModelID("gpt-5"), WithTradeLimit(5))
	if err != nil {
		t.Fatalf("Trades returned error: %v", err)
	}
	if len(resp.Trades) != 1 {
		t.Fatalf("expected 1 trade, got %d", len(resp.Trades))
	}
	if resp.Trades[0].ModelID != "gpt-5" {
		t.Fatalf("unexpected model %s", resp.Trades[0].ModelID)
	}
}

func TestClientConversations(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/conversations" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		resp := ConversationsResponse{
			Conversations: []Conversation{
				{
					ID:      "conv-1",
					ModelID: "gpt-5",
					LLMResponse: map[string]ConversationSignal{
						"BTC": {Coin: "BTC", Signal: "hold"},
					},
				},
			},
		}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	resp, err := client.Conversations(context.Background())
	if err != nil {
		t.Fatalf("Conversations returned error: %v", err)
	}
	if len(resp.Conversations) != 1 {
		t.Fatalf("expected 1 conversation, got %d", len(resp.Conversations))
	}
	if _, ok := resp.Conversations[0].LLMResponse["BTC"]; !ok {
		t.Fatalf("expected BTC signal in response")
	}
}

func TestClientLastMarker(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Response{LastHourlyMarkerRead: 42})
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
	)

	marker, err := client.LastMarker(context.Background())
	if err != nil {
		t.Fatalf("LastMarker error: %v", err)
	}
	if marker != 42 {
		t.Fatalf("unexpected marker %d", marker)
	}
}
