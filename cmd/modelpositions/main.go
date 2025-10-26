package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/dm-vev/nof1api"
)

func main() {
	modelID := os.Getenv("NOF1_MODEL_ID")
	if modelID == "" {
		log.Fatal("set NOF1_MODEL_ID to the model you wish to inspect")
	}

	client := nof1api.NewClient()
	account, err := client.AccountTotalsByModel(context.Background(), modelID)
	if err != nil {
		log.Fatalf("load account totals: %v", err)
	}

	fmt.Printf("%s equity: %.2f USD (PnL %.2f%% since inception)\n",
		account.ModelID, account.DollarEquity, account.CumPnLPct)

	longs := nof1api.FilterPositions(
		account.Positions,
		func(p nof1api.Position) bool { return p.Quantity > 0 },
		nof1api.UnrealizedPnLAtLeast(0),
	)

	if len(longs) == 0 {
		fmt.Println("Нет открытых лонгов с положительным PnL.")
		return
	}

	fmt.Println("Открытые длинные позиции с плюсовым результатом:")
	for sym, pos := range longs {
		fmt.Printf("%s: qty %.4f @ %.2f → %.2f | UnrPnL: %.2f | Leverage: x%.1f\n",
			sym, pos.Quantity, pos.EntryPrice, pos.CurrentPrice, pos.UnrealizedPnL, pos.Leverage)
	}
}
