package service

import (
	"testing"
	"time"
)

func TestBuildSummary(t *testing.T) {
	older := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 15, 10, 30, 0, 0, time.UTC)
	events := []Event{
		{Tool: "copilot", Quantity: 10, CostUSD: 0.1, Timestamp: newer},
		{Tool: "copilot", Quantity: 5, CostUSD: 0.2, Timestamp: older},
		{Tool: "devin", Quantity: 2.5, CostUSD: 4.5, Timestamp: older},
	}

	got := BuildSummary("dev-123", "2026-12", events)

	if got.TotalEvents != 3 || got.TotalCostUSD != 4.8 {
		t.Errorf("totais errados: %d eventos, US$ %v", got.TotalEvents, got.TotalCostUSD)
	}
	want := ToolSummary{Quantity: 15, CostUSD: 0.3, Events: 2}
	if got.ByTool["copilot"] != want {
		t.Errorf("copilot: esperava %+v, veio %+v", want, got.ByTool["copilot"])
	}
	if got.LastActivity == nil || !got.LastActivity.Equal(newer) {
		t.Errorf("última atividade errada: %v", got.LastActivity)
	}
}

func TestBuildSummaryWithoutEvents(t *testing.T) {
	got := BuildSummary("dev-123", "2026-10", nil)

	if got.TotalEvents != 0 || got.TotalCostUSD != 0 || got.LastActivity != nil {
		t.Errorf("esperava resumo zerado, veio %+v", got)
	}
}
