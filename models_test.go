package nof1api

import (
	"encoding/json"
	"testing"
)

func TestExitPlanFieldUnmarshalObject(t *testing.T) {
	payload := []byte(`{"profit_target":2.5,"stop_loss":-1,"invalidation_condition":"break"}`)

	var field ExitPlanField
	if err := json.Unmarshal(payload, &field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if field.ExitPlan == nil {
		t.Fatal("expected exit plan to be populated")
	}
	if field.ExitPlan.ProfitTarget != 2.5 {
		t.Fatalf("unexpected profit target: %.2f", field.ExitPlan.ProfitTarget)
	}
}

func TestExitPlanFieldUnmarshalString(t *testing.T) {
	payload := []byte(`"text"`)

	var field ExitPlanField
	if err := json.Unmarshal(payload, &field); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if field.ExitPlan != nil {
		t.Fatal("expected exit plan to remain nil")
	}
}

func TestResponseAccount(t *testing.T) {
	response := Response{
		AccountTotals: []AccountTotal{
			{ModelID: "alpha"},
			{ModelID: "beta"},
		},
	}

	_, ok := response.Account("alpha")
	if !ok {
		t.Fatal("expected model alpha to be found")
	}

	_, ok = response.Account("missing")
	if ok {
		t.Fatal("did not expect missing model to be found")
	}
}
