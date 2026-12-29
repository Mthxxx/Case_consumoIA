package service

import (
	"math"
	"time"
)

type ToolSummary struct {
	Quantity float64 `json:"quantity"`
	CostUSD  float64 `json:"cost_usd"`
	Events   int     `json:"events"`
}

type Summary struct {
	DeveloperID  string                 `json:"developer_id"`
	Month        string                 `json:"month"`
	TotalCostUSD float64                `json:"total_cost_usd"`
	TotalEvents  int                    `json:"total_events"`
	ByTool       map[string]ToolSummary `json:"by_tool"`
	LastActivity *time.Time             `json:"last_activity"`
}

// BuildSummary soma os eventos de um mês, no total e por ferramenta.
func BuildSummary(developerID, month string, events []Event) Summary {
	summary := Summary{
		DeveloperID: developerID,
		Month:       month,
		ByTool:      map[string]ToolSummary{},
	}

	for _, e := range events {
		tool := summary.ByTool[e.Tool]
		tool.Events++
		tool.Quantity = round(tool.Quantity + e.Quantity)
		tool.CostUSD = round(tool.CostUSD + e.CostUSD)
		summary.ByTool[e.Tool] = tool

		summary.TotalEvents++
		summary.TotalCostUSD = round(summary.TotalCostUSD + e.CostUSD)

		if summary.LastActivity == nil || e.Timestamp.After(*summary.LastActivity) {
			last := e.Timestamp
			summary.LastActivity = &last
		}
	}

	return summary
}

// round evita resíduos de ponto flutuante, como 0.30000000000000004.
func round(value float64) float64 {
	return math.Round(value*1e6) / 1e6
}
