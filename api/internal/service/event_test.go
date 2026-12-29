package service

import (
	"testing"
	"time"
)

var now = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func validInput() EventInput {
	return EventInput{
		EventID:     "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
		DeveloperID: "dev-123",
		Tool:        "devin",
		Quantity:    12.5,
		CostUSD:     28.13,
		Timestamp:   "2026-12-15T10:30:00Z",
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name      string
		change    func(in *EventInput)
		wantField string
	}{
		{"evento válido", func(in *EventInput) {}, ""},
		{"custo zero é aceito", func(in *EventInput) { in.CostUSD = 0.0 }, ""},
		{"UUID inválido", func(in *EventInput) { in.EventID = "123" }, "event_id"},
		{"developer vazio", func(in *EventInput) { in.DeveloperID = "  " }, "developer_id"},
		{"ferramenta desconhecida", func(in *EventInput) { in.Tool = "cursor" }, "tool"},
		{"quantidade zero", func(in *EventInput) { in.Quantity = 0.0 }, "quantity"},
		{"quantidade como texto", func(in *EventInput) { in.Quantity = "10" }, "quantity"},
		{"custo negativo", func(in *EventInput) { in.CostUSD = -1.0 }, "cost_usd"},
		{"custo ausente", func(in *EventInput) { in.CostUSD = nil }, "cost_usd"},
		{"data mal formatada", func(in *EventInput) { in.Timestamp = "15/12/2026" }, "timestamp"},
		{"data no futuro", func(in *EventInput) { in.Timestamp = "2026-12-21T00:00:00Z" }, "timestamp"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.change(&in)

			_, errs := Validate(in, now)

			if tt.wantField == "" {
				if len(errs) != 0 {
					t.Fatalf("não esperava erros: %v", errs)
				}
				return
			}
			if len(errs) != 1 || errs[0].Field != tt.wantField {
				t.Fatalf("esperava erro em %q, veio %v", tt.wantField, errs)
			}
		})
	}
}

func TestValidateReturnsAllErrors(t *testing.T) {
	_, errs := Validate(EventInput{}, now)

	if len(errs) != 6 {
		t.Fatalf("esperava 6 erros, veio %d: %v", len(errs), errs)
	}
}
