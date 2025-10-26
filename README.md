# nof1api

Go SDK for the [nof1.ai](https://nof1.ai) account totals endpoint.  
It wraps the public API into typed models, request helpers, filters and ready-to-run examples so that you can build dashboards, automations or CLI tooling in minutes.

## Installation

```bash
go get github.com/dm-vev/nof1api
```

## Quick start

```go
package main

import (
	"context"
	"fmt"

	"github.com/dm-vev/nof1api"
)

func main() {
	client := nof1api.NewClient()
	resp, err := client.AccountTotals(context.Background(), nof1api.WithLastMarker(200))
	if err != nil {
		panic(err)
	}

	fmt.Printf("Last marker: %d\n", resp.LastHourlyMarkerRead)
	for _, account := range resp.AccountTotals {
		fmt.Printf("%s equity=%.2f PnL=%.2f%%\n", account.ModelID, account.DollarEquity, account.CumPnLPct)
	}
}
```

## Ready-to-run examples

All examples live inside `cmd/`:

- `cmd/example`: fetch totals starting from a marker and print everything with filters.
- `cmd/lastmarker`: print only the latest marker (good for schedulers).
- `cmd/modelpositions`: load a single model (configured via `NOF1_MODEL_ID`) and show profitable longs.

Run any example with `go run ./cmd/<name>`.

## Development

```bash
gofmt -w .
go test ./...
```

PRs and issues welcome!
# nof1api
