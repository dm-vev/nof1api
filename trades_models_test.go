package nof1api

import (
	"encoding/json"
	"os"
	"testing"
)

func TestTradeIsProfitable(t *testing.T) {
	trade := Trade{RealizedNetPnL: 10}
	if !trade.IsProfitable() {
		t.Fatal("expected profitable trade")
	}
	trade.RealizedNetPnL = -1
	if trade.IsProfitable() {
		t.Fatal("expected unprofitable trade")
	}
}

func TestTradesFixtureUnmarshal(t *testing.T) {
	data, err := os.ReadFile("trades.json")
	if err != nil {
		t.Fatalf("read trades fixture: %v", err)
	}

	var resp TradesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("unmarshal trades: %v", err)
	}
	if len(resp.Trades) == 0 {
		t.Fatal("expected fixture to contain trades")
	}
	if resp.Trades[0].Symbol == "" {
		t.Fatal("expected symbol to be populated")
	}
}
