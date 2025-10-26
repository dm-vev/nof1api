package main

import (
	"context"
	"fmt"
	"log"

	"github.com/dm-vev/nof1api"
)

func main() {
	client := nof1api.NewClient()

	resp, err := client.AccountTotals(context.Background(), nof1api.WithLastMarker(211))
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	fmt.Printf("Последний часовой маркер: %d\n", resp.LastHourlyMarkerRead)

	models := nof1api.FilterAccounts(resp.AccountTotals, nof1api.MinEquity(1000))
	for _, account := range models {
		fmt.Printf("=== %s (%.2f USD, PnL %.2f%%) ===\n", account.ModelID, account.DollarEquity, account.CumPnLPct)
		positions := nof1api.FilterPositions(account.Positions)
		for sym, pos := range positions {
			fmt.Printf("%s: qty %.4f @ %.2f → %.2f | UnrPnL: %.2f | Leverage: x%.0f\n",
				sym, pos.Quantity, pos.EntryPrice, pos.CurrentPrice, pos.UnrealizedPnL, pos.Leverage)
		}
		fmt.Println()
	}
}
