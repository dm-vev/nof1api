package nof1api

import (
	"encoding/json"
	"errors"
)

// ErrModelNotFound is returned when a requested model cannot be found in the response payload.
var ErrModelNotFound = errors.New("nof1api: model not found")

// Response represents the payload returned by the /account-totals endpoint.
type Response struct {
	AccountTotals        []AccountTotal `json:"accountTotals"`
	LastHourlyMarkerRead int            `json:"lastHourlyMarkerRead"`
	ServerTime           float64        `json:"serverTime"`
}

// Account retrieves a specific model entry from the response.
func (r Response) Account(modelID string) (AccountTotal, bool) {
	for _, account := range r.AccountTotals {
		if account.ModelID == modelID {
			return account, true
		}
	}
	return AccountTotal{}, false
}

// ExitPlan defines optional exit information for a position.
type ExitPlan struct {
	ProfitTarget          float64 `json:"profit_target"`
	StopLoss              float64 `json:"stop_loss"`
	InvalidationCondition string  `json:"invalidation_condition"`
}

// ExitPlanField wraps ExitPlan to gracefully handle string/null payloads from the API.
type ExitPlanField struct {
	*ExitPlan
}

// UnmarshalJSON implements custom parsing where exit_plan may be returned as a string or object.
func (e *ExitPlanField) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if data[0] == '"' || data[0] == 'n' { // handle quoted text and null
		return nil
	}

	var plan ExitPlan
	if err := json.Unmarshal(data, &plan); err != nil {
		return err
	}
	e.ExitPlan = &plan
	return nil
}

// Position describes a single open trade.
type Position struct {
	EntryOID         int64         `json:"entry_oid"`
	RiskUSD          float64       `json:"risk_usd"`
	Confidence       float64       `json:"confidence"`
	ExitPlan         ExitPlanField `json:"exit_plan"`
	EntryTime        float64       `json:"entry_time"`
	Symbol           string        `json:"symbol"`
	EntryPrice       float64       `json:"entry_price"`
	Margin           float64       `json:"margin"`
	CurrentPrice     float64       `json:"current_price"`
	Quantity         float64       `json:"quantity"`
	UnrealizedPnL    float64       `json:"unrealized_pnl"`
	Leverage         float64       `json:"leverage"`
	LiquidationPrice float64       `json:"liquidation_price"`
	ClosedPnL        float64       `json:"closed_pnl"`
	Commission       float64       `json:"commission"`
	WaitForFill      bool          `json:"wait_for_fill"`
}

// AccountTotal aggregates equity and position information for a specific model.
type AccountTotal struct {
	ID                       string              `json:"id"`
	Timestamp                float64             `json:"timestamp"`
	ModelID                  string              `json:"model_id"`
	CumPnLPct                float64             `json:"cum_pnl_pct"`
	TotalUnrealizedPnL       float64             `json:"total_unrealized_pnl"`
	DollarEquity             float64             `json:"dollar_equity"`
	Positions                map[string]Position `json:"positions"`
	SinceInceptionHourlyMark int                 `json:"since_inception_hourly_marker"`
}

// PositionBySymbol returns a copy of the position for a given ticker.
func (a AccountTotal) PositionBySymbol(symbol string) (Position, bool) {
	if a.Positions == nil {
		return Position{}, false
	}
	pos, ok := a.Positions[symbol]
	return pos, ok
}
