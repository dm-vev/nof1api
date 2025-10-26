package nof1api

import "testing"

func TestFilterAccounts(t *testing.T) {
	accounts := []AccountTotal{
		{ModelID: "alpha", DollarEquity: 500},
		{ModelID: "beta", DollarEquity: 2000},
		{ModelID: "alpha", DollarEquity: 1500},
	}

	filtered := FilterAccounts(accounts, ModelIDEquals("alpha"), MinEquity(1000))
	if len(filtered) != 1 {
		t.Fatalf("expected 1 account, got %d", len(filtered))
	}
	if filtered[0].DollarEquity != 1500 {
		t.Fatalf("unexpected equity %.2f", filtered[0].DollarEquity)
	}
}

func TestFilterPositions(t *testing.T) {
	positions := map[string]Position{
		"BTC": {Symbol: "BTC", UnrealizedPnL: 10},
		"ETH": {Symbol: "ETH", UnrealizedPnL: -2},
	}

	filtered := FilterPositions(positions, SymbolEquals("BTC"), UnrealizedPnLAtLeast(5))
	if len(filtered) != 1 {
		t.Fatalf("expected 1 position, got %d", len(filtered))
	}
	if _, ok := filtered["BTC"]; !ok {
		t.Fatal("expected BTC to pass filters")
	}
}
