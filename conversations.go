package nof1api

import "encoding/json"

// ConversationsResponse models the payload returned by the /conversations endpoint.
type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
}

// Conversation captures a single LLM planning/execution cycle exposed by the API.
type Conversation struct {
	ID              string              `json:"id"`
	UserPrompt      string              `json:"user_prompt"`
	Skill           string              `json:"skill"`
	ModelID         string              `json:"model_id"`
	RunID           string              `json:"run_id"`
	CycleID         int                 `json:"cycle_id"`
	Timestamp       float64             `json:"timestamp"`
	InsertedAt      float64             `json:"inserted_at"`
	COTTraceSummary string              `json:"cot_trace_summary"`
	COTTrace        ConversationSignals `json:"cot_trace"`
	LLMResponse     ConversationSignals `json:"llm_response"`
}

// ConversationSignal summarizes the AI's plan for a single asset.
type ConversationSignal struct {
	Coin                  string  `json:"coin"`
	Quantity              float64 `json:"quantity"`
	StopLoss              float64 `json:"stop_loss"`
	ProfitTarget          float64 `json:"profit_target"`
	InvalidationCondition string  `json:"invalidation_condition"`
	Justification         string  `json:"justification"`
	Confidence            float64 `json:"confidence"`
	Leverage              float64 `json:"leverage"`
	RiskUSD               float64 `json:"risk_usd"`
	Signal                string  `json:"signal"`
}

// UnmarshalJSON allows ConversationSignal to be tolerant to string/null values.
// When the API returns a plain string or null instead of an object, we keep the zero value.
func (s *ConversationSignal) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	if data[0] == '"' || data[0] == 'n' { // quoted string or null
		return nil
	}
	type alias ConversationSignal
	var tmp alias
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*s = ConversationSignal(tmp)
	return nil
}

// ConversationSignals is a string-or-object tolerant map for signals.
// The API may return a JSON object or sometimes a string/null; the latter is ignored.
type ConversationSignals map[string]ConversationSignal

// UnmarshalJSON allows ConversationSignals to accept string/null or an object map.
func (m *ConversationSignals) UnmarshalJSON(data []byte) error {
	if len(data) == 0 {
		return nil
	}
	// Ignore string or null values gracefully
	if data[0] == '"' || data[0] == 'n' { // string or null
		return nil
	}
	var tmp map[string]ConversationSignal
	if err := json.Unmarshal(data, &tmp); err != nil {
		return err
	}
	*m = tmp
	return nil
}
