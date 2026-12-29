package service

import (
	"regexp"
	"strings"
	"time"
)

type Event struct {
	EventID     string    `json:"event_id"`
	DeveloperID string    `json:"developer_id,omitempty"`
	Tool        string    `json:"tool"`
	Quantity    float64   `json:"quantity"`
	CostUSD     float64   `json:"cost_usd"`
	Timestamp   time.Time `json:"timestamp"`
}

// EventInput é o corpo recebido no POST /events. Os campos são "any" para que
// um tipo errado vire erro daquele campo, sem esconder os demais erros.
type EventInput struct {
	EventID     any `json:"event_id"`
	DeveloperID any `json:"developer_id"`
	Tool        any `json:"tool"`
	Quantity    any `json:"quantity"`
	CostUSD     any `json:"cost_usd"`
	Timestamp   any `json:"timestamp"`
}

type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

var uuidRegex = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

var validTools = map[string]bool{"devin": true, "copilot": true, "bedrock": true}

// Validate confere todos os campos e devolve todos os erros encontrados.
func Validate(in EventInput, now time.Time) (Event, []FieldError) {
	var event Event
	var errs []FieldError

	addError := func(field, message string) {
		errs = append(errs, FieldError{Field: field, Message: message})
	}

	id, _ := in.EventID.(string)
	event.EventID = strings.ToLower(id)
	if !uuidRegex.MatchString(event.EventID) {
		addError("event_id", "é obrigatório e deve ser um UUID válido")
	}

	developerID, _ := in.DeveloperID.(string)
	event.DeveloperID = strings.TrimSpace(developerID)
	if event.DeveloperID == "" {
		addError("developer_id", "é obrigatório")
	}

	event.Tool, _ = in.Tool.(string)
	if !validTools[event.Tool] {
		addError("tool", "deve ser um de: devin, copilot, bedrock")
	}

	quantity, ok := in.Quantity.(float64)
	if !ok || quantity <= 0 {
		addError("quantity", "deve ser um número maior que 0")
	}
	event.Quantity = quantity

	cost, ok := in.CostUSD.(float64)
	if !ok || cost < 0 {
		addError("cost_usd", "deve ser um número maior ou igual a 0")
	}
	event.CostUSD = cost

	timestamp, _ := in.Timestamp.(string)
	parsed, err := time.Parse(time.RFC3339, timestamp)
	switch {
	case err != nil:
		addError("timestamp", "é obrigatório no formato ISO-8601 (ex.: 2026-12-15T10:30:00Z)")
	case parsed.After(now):
		addError("timestamp", "não pode estar no futuro")
	}
	event.Timestamp = parsed.UTC()

	return event, errs
}
