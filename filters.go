package nof1api

// AccountFilter filters account totals.
type AccountFilter func(AccountTotal) bool

// PositionFilter filters positions inside an account.
type PositionFilter func(Position) bool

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
