package nof1api

// AccountFilter filters account totals.
type AccountFilter func(AccountTotal) bool

// PositionFilter filters positions inside an account.
type PositionFilter func(Position) bool

// TradeFilter filters completed trades.
type TradeFilter func(Trade) bool

// FilterAccounts applies filters to account totals and returns a new slice.
func FilterAccounts(accounts []AccountTotal, filters ...AccountFilter) []AccountTotal {
	if len(filters) == 0 {
		cp := make([]AccountTotal, len(accounts))
		copy(cp, accounts)
		return cp
	}

	var result []AccountTotal
	for _, account := range accounts {
		if applyAccountFilters(account, filters...) {
			result = append(result, account)
		}
	}
	return result
}

// FilterPositions returns a filtered map of positions that pass the provided filters.
func FilterPositions(positions map[string]Position, filters ...PositionFilter) map[string]Position {
	if len(filters) == 0 {
		cp := make(map[string]Position, len(positions))
		for k, v := range positions {
			cp[k] = v
		}
		return cp
	}

	result := make(map[string]Position)
	for symbol, position := range positions {
		if applyPositionFilters(position, filters...) {
			result[symbol] = position
		}
	}
	return result
}

// FilterTrades returns a slice with trades that pass every provided filter.
func FilterTrades(trades []Trade, filters ...TradeFilter) []Trade {
	if len(filters) == 0 {
		cp := make([]Trade, len(trades))
		copy(cp, trades)
		return cp
	}

	var result []Trade
	for _, trade := range trades {
		if applyTradeFilters(trade, filters...) {
			result = append(result, trade)
		}
	}
	return result
}

// ModelIDEquals returns an account filter that keeps only the provided model id.
func ModelIDEquals(modelID string) AccountFilter {
	return func(account AccountTotal) bool {
		return account.ModelID == modelID
	}
}

// MinEquity returns an account filter that keeps accounts with equity above min.
func MinEquity(min float64) AccountFilter {
	return func(account AccountTotal) bool {
		return account.DollarEquity >= min
	}
}

// SymbolEquals filters positions by ticker symbol.
func SymbolEquals(symbol string) PositionFilter {
	return func(position Position) bool {
		return position.Symbol == symbol
	}
}

// UnrealizedPnLAtLeast filters positions by unrealized profit threshold.
func UnrealizedPnLAtLeast(min float64) PositionFilter {
	return func(position Position) bool {
		return position.UnrealizedPnL >= min
	}
}

// TradeModelIDEquals filters trades by model identifier.
func TradeModelIDEquals(modelID string) TradeFilter {
	return func(trade Trade) bool {
		return trade.ModelID == modelID
	}
}

// TradeSymbolEquals filters trades by symbol.
func TradeSymbolEquals(symbol string) TradeFilter {
	return func(trade Trade) bool {
		return trade.Symbol == symbol
	}
}

// TradeSideEquals filters trades by long/short side.
func TradeSideEquals(side string) TradeFilter {
	return func(trade Trade) bool {
		return trade.Side == side
	}
}

// TradeTypeEquals filters trades by trade type (e.g. long, short).
func TradeTypeEquals(tradeType string) TradeFilter {
	return func(trade Trade) bool {
		return trade.TradeType == tradeType
	}
}

// TradeNetPnLAtLeast keeps trades with realized net PnL greater or equal to min.
func TradeNetPnLAtLeast(min float64) TradeFilter {
	return func(trade Trade) bool {
		return trade.RealizedNetPnL >= min
	}
}

func applyAccountFilters(account AccountTotal, filters ...AccountFilter) bool {
	for _, filter := range filters {
		if !filter(account) {
			return false
		}
	}
	return true
}

func applyPositionFilters(position Position, filters ...PositionFilter) bool {
	for _, filter := range filters {
		if !filter(position) {
			return false
		}
	}
	return true
}

func applyTradeFilters(trade Trade, filters ...TradeFilter) bool {
	for _, filter := range filters {
		if !filter(trade) {
			return false
		}
	}
	return true
}
