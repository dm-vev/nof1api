package nof1api_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/dm-vev/nof1api"
)

func ExampleClient_AccountTotals() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(nof1api.Response{
			AccountTotals: []nof1api.AccountTotal{
				{ModelID: "alpha", DollarEquity: 1500, CumPnLPct: 12.5},
			},
			LastHourlyMarkerRead: 100,
		})
	}))
	defer server.Close()

	client := nof1api.NewClient(
		nof1api.WithBaseURL(server.URL),
		nof1api.WithHTTPClient(server.Client()),
	)

	resp, _ := client.AccountTotals(context.Background())
	fmt.Println(resp.LastHourlyMarkerRead)
	for _, account := range resp.AccountTotals {
		fmt.Println(account.ModelID, account.DollarEquity)
	}
	// Output:
	// 100
	// alpha 1500
}

func ExampleFilterAccounts() {
	accounts := []nof1api.AccountTotal{
		{ModelID: "alpha", DollarEquity: 800},
		{ModelID: "beta", DollarEquity: 2000},
	}

	filtered := nof1api.FilterAccounts(accounts, nof1api.MinEquity(1000))
	for _, account := range filtered {
		fmt.Println(account.ModelID)
	}
	// Output:
	// beta
}

func ExampleClient_Trades() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(nof1api.TradesResponse{
			Trades: []nof1api.Trade{
				{ModelID: "alpha", Symbol: "BTC", RealizedNetPnL: 42.5, Side: "long"},
			},
		})
	}))
	defer server.Close()

	client := nof1api.NewClient(
		nof1api.WithBaseURL(server.URL),
		nof1api.WithHTTPClient(server.Client()),
	)

	resp, _ := client.Trades(context.Background())
	winners := nof1api.FilterTrades(resp.Trades, nof1api.TradeNetPnLAtLeast(10))
	for _, trade := range winners {
		fmt.Println(trade.ModelID, trade.Symbol, trade.Side)
	}
	// Output:
	// alpha BTC long
}

func ExampleClient_Conversations() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(nof1api.ConversationsResponse{
			Conversations: []nof1api.Conversation{
				{
					ID:         "conv-1",
					ModelID:    "alpha",
					Skill:      "swing",
					UserPrompt: "latest signals",
					LLMResponse: map[string]nof1api.ConversationSignal{
						"BTC": {Coin: "BTC", Signal: "hold"},
					},
				},
			},
		})
	}))
	defer server.Close()

	client := nof1api.NewClient(
		nof1api.WithBaseURL(server.URL),
		nof1api.WithHTTPClient(server.Client()),
	)

	resp, _ := client.Conversations(context.Background())
	for _, conversation := range resp.Conversations {
		fmt.Println(conversation.ID, len(conversation.LLMResponse))
	}
	// Output:
	// conv-1 1
}
