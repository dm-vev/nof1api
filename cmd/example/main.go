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

	// Дополнительно: выведем последние разговоры (signals) из /conversations
	convs, err := client.Conversations(context.Background())
	if err != nil {
		log.Fatalf("conversations request failed: %v", err)
	}
	fmt.Printf("Последние разговоры: %d\n", len(convs.Conversations))
	max := 5
	if len(convs.Conversations) < max {
		max = len(convs.Conversations)
	}
	for i := 0; i < max; i++ {
		c := convs.Conversations[i]
		fmt.Printf("- %s model=%s skill=%s signals=%d\n", c.ID, c.ModelID, c.Skill, len(c.LLMResponse))
		if c.UserPrompt != "" {
			fmt.Println("  Prompt:")
			fmt.Println("  ", c.UserPrompt)
		}
		if c.COTTraceSummary != "" {
			fmt.Println("  Summary:")
			fmt.Println("  ", c.COTTraceSummary)
		}
		if len(c.LLMResponse) > 0 {
			fmt.Println("  Signals:")
			shown := 0
			for coin, sig := range c.LLMResponse {
				// limit detailed signals to keep output concise
				if shown >= 6 { // up to 6 coins like your sample
					break
				}
				fmt.Printf("    %s: %s qty=%.4f pt=%.4f sl=%.4f lev=x%.0f conf=%.2f\n",
					coin, sig.Signal, sig.Quantity, sig.ProfitTarget, sig.StopLoss, sig.Leverage, sig.Confidence)
				shown++
			}
		}
	}
}
