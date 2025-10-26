package nof1api

// TradesResponse is the payload returned by the /trades endpoint.
type TradesResponse struct {
	Trades []Trade `json:"trades"`
}

// Trade describes a single completed trade as returned by the API.
type Trade struct {
	ID                     string        `json:"id"`
	TradeID                string        `json:"trade_id"`
	ModelID                string        `json:"model_id"`
	TradeType              string        `json:"trade_type"`
	Side                   string        `json:"side"`
	Symbol                 string        `json:"symbol"`
	Quantity               float64       `json:"quantity"`
	EntrySize              float64       `json:"entry_sz"`
	ExitSize               float64       `json:"exit_sz"`
	EntryPrice             float64       `json:"entry_price"`
	ExitPrice              float64       `json:"exit_price"`
	EntryTime              float64       `json:"entry_time"`
	ExitTime               float64       `json:"exit_time"`
	EntryHumanTime         string        `json:"entry_human_time"`
	ExitHumanTime          string        `json:"exit_human_time"`
	EntryOID               int64         `json:"entry_oid"`
	ExitOID                int64         `json:"exit_oid"`
	EntryTID               int64         `json:"entry_tid"`
	ExitTID                int64         `json:"exit_tid"`
	EntryCrossed           bool          `json:"entry_crossed"`
	ExitCrossed            bool          `json:"exit_crossed"`
	EntryCommissionDollars float64       `json:"entry_commission_dollars"`
	ExitCommissionDollars  float64       `json:"exit_commission_dollars"`
	TotalCommissionDollars float64       `json:"total_commission_dollars"`
	EntryClosedPnL         float64       `json:"entry_closed_pnl"`
	ExitClosedPnL          float64       `json:"exit_closed_pnl"`
	RealizedGrossPnL       float64       `json:"realized_gross_pnl"`
	RealizedNetPnL         float64       `json:"realized_net_pnl"`
	EntryLiquidation       *float64      `json:"entry_liquidation"`
	ExitLiquidation        *float64      `json:"exit_liquidation"`
	ExitPlan               ExitPlanField `json:"exit_plan"`
	Confidence             float64       `json:"confidence"`
	Leverage               float64       `json:"leverage"`
}

// IsProfitable reports whether the realized net PnL is positive.
func (t Trade) IsProfitable() bool {
	return t.RealizedNetPnL > 0
}
