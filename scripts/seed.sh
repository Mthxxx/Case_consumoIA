#!/usr/bin/env bash
# Popula a API com eventos de exemplo. Uso: ./scripts/seed.sh
# Os IDs são fixos, então rodar de novo devolve 409 e não duplica nada.
set -euo pipefail

API_URL="${API_URL:-http://localhost:8080}"

post() {
  curl -sS -X POST "$API_URL/events" \
    -H "Content-Type: application/json" \
    -d "$1" \
    -w " -> HTTP %{http_code}\n"
}

# número, developer, ferramenta, quantidade, custo, timestamp
event() {
  post "{\"event_id\":\"00000000-0000-4000-8000-$(printf '%012d' "$1")\",\"developer_id\":\"$2\",\"tool\":\"$3\",\"quantity\":$4,\"cost_usd\":$5,\"timestamp\":\"$6\"}"
}

echo "== Eventos válidos =="
event 1  dev-123 devin   12.5  28.13 2026-11-05T10:30:00Z
event 2  dev-123 copilot 40    1.60  2026-11-12T14:00:00Z
event 3  dev-123 bedrock 25000 9.75  2026-11-20T09:15:00Z
event 4  dev-123 devin   2     4.50  2026-12-02T10:30:00Z
event 5  dev-123 copilot 15    0.60  2026-12-05T09:12:00Z
event 6  dev-123 bedrock 52000 19.90 2026-12-10T16:45:00Z
event 7  dev-123 devin   8     18.00 2026-12-15T10:30:00Z
event 8  dev-456 devin   5     11.25 2026-11-03T08:00:00Z
event 9  dev-456 copilot 120   4.80  2026-11-25T17:20:00Z
event 10 dev-456 bedrock 98000 37.40 2026-12-01T11:00:00Z
event 11 dev-456 devin   3.5   7.88  2026-12-09T13:30:00Z
event 12 dev-456 copilot 60    2.40  2026-12-18T15:10:00Z
event 13 dev-789 bedrock 15000 5.70  2026-11-10T10:00:00Z
event 14 dev-789 copilot 33    1.32  2026-11-28T18:00:00Z
event 15 dev-789 devin   10    22.50 2026-12-04T09:00:00Z
event 16 dev-789 bedrock 74000 28.12 2026-12-14T12:00:00Z
event 17 dev-789 copilot 22    0.88  2026-12-20T08:45:00Z

echo
echo "== Eventos inválidos (esperado: 400) =="
event 101 dev-123 cursor  0    1.00 2026-12-15T10:30:00Z
event 102 ""      devin   2    -5   2026-12-15T10:30:00Z
post '{"event_id":"abc","developer_id":"dev-123","tool":"copilot","quantity":1,"cost_usd":1,"timestamp":"2099-01-01T00:00:00Z"}'
