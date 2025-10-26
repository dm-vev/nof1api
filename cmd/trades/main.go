package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/dm-vev/nof1api"
)

func main() {
	ctx := context.Background()
	client := nof1api.NewClient()

	var opts []nof1api.TradeQueryOption
	if modelID := os.Getenv("NOF1_MODEL_ID"); modelID != "" {
		opts = append(opts, nof1api.WithTradeModelID(modelID))
	}
	if symbol := os.Getenv("NOF1_SYMBOL"); symbol != "" {
		opts = append(opts, nof1api.WithTradeSymbol(symbol))
	}

	resp, err := client.Trades(ctx, opts...)
	if err != nil {
		log.Fatalf("request failed: %v", err)
	}

	minPnL := 100.0
	if v := os.Getenv("NOF1_MIN_REALIZED_PNL"); v != "" {
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			minPnL = parsed
		}
	}

	filters := []nof1api.TradeFilter{nof1api.TradeNetPnLAtLeast(minPnL)}
	if modelID := os.Getenv("NOF1_MODEL_ID"); modelID != "" {
		filters = append(filters, nof1api.TradeModelIDEquals(modelID))
	}
	if symbol := os.Getenv("NOF1_SYMBOL"); symbol != "" {
		filters = append(filters, nof1api.TradeSymbolEquals(symbol))
	}

	trades := nof1api.FilterTrades(resp.Trades, filters...)

	fmt.Printf("Fetched %d trades, showing %d trades with net PnL >= %.2f\n", len(resp.Trades), len(trades), minPnL)
	for _, trade := range trades {
		fmt.Printf("%s %s %s qty %.4f entry %.2f exit %.2f netPnL %.2f\n",
			trade.ModelID,
			trade.Symbol,
			trade.Side,
			trade.Quantity,
			trade.EntryPrice,
			trade.ExitPrice,
			trade.RealizedNetPnL,
		)
	}
}
