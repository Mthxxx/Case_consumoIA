# AI Usage Tracker

Registro e consulta de eventos de consumo de Devin, Copilot e Bedrock.
API em Go, DynamoDB no LocalStack e tela em Angular.

## Como rodar

Precisa apenas de Docker com Docker Compose.

```bash
docker compose up
```

- Tela: http://localhost:4200
- API: http://localhost:8080

Com o ambiente no ar, em outro terminal (no Windows, use o Git Bash):

```bash
bash scripts/seed.sh
```

Na tela, consulte `dev-123`, `dev-456` ou `dev-789` nos meses 2026-11 e 2026-12.
Depois de alterar o código, use `docker compose up --build`.
Os dados ficam só na memória do LocalStack e somem quando o ambiente é recriado.

## Testes

```bash
(cd api && go test ./...)                              # Go 1.25+
(cd frontend && npm ci && npm test -- --watch=false)   # Node 22+
```

Para rodar o frontend fora do Docker: `npm start` (a API precisa estar no ar).

## API

```bash
curl -X POST http://localhost:8080/events -H "Content-Type: application/json" -d '{
  "event_id": "8f14e45f-ceea-4c6a-a1b2-3d4e5f6a7b8c",
  "developer_id": "dev-123",
  "tool": "devin",
  "quantity": 12.5,
  "cost_usd": 28.13,
  "timestamp": "2026-12-15T10:30:00Z"
}'

curl "http://localhost:8080/developers/dev-123/events?limit=5"
curl "http://localhost:8080/developers/dev-123/summary?month=2026-12"
curl http://localhost:8080/health
```

| Status | Quando |
|---|---|
| 201 | evento gravado |
| 400 | evento ou parâmetro inválido (devolve a lista de erros) |
| 404 | developer sem nenhum evento |
| 409 | `event_id` já registrado |
| 503 | `/health` sem acesso ao DynamoDB |

## Modelagem do DynamoDB

Uma tabela (`ai-usage`) com partition key `pk` e sort key `sk`.

| Item | pk | sk |
|---|---|---|
| Evento | `DEV#<developer_id>` | `<timestamp>#<event_id>` |
| Marcador | `EVENT#<event_id>` | `EVENT` |

- **Listagem:** as consultas são sempre por developer, então ele é a partition key.
  Como a sort key começa pela data, basta ler de trás para frente com `Limit`.
- **Resumo:** `begins_with(sk, "2026-12")` traz só os eventos do mês, sem `Scan`.
  A consulta percorre todas as páginas.
- **Ordenação:** o timestamp é gravado em UTC com largura fixa, para a ordem do
  texto ser a ordem do tempo. O `event_id` evita colisão no mesmo instante.
- **Duplicados:** o marcador e o evento são gravados na mesma transação. Se o
  marcador já existe, nada é gravado e a API responde 409, mesmo que o reenvio
  venha com outro timestamp.

## Organização

```
api/cmd/api          inicialização e configuração
api/internal/handler     HTTP
api/internal/service     validação e cálculo do resumo
api/internal/repository  DynamoDB
frontend/src/app         tela, componentes e service
```

Configuração da API por variáveis de ambiente: `DYNAMODB_ENDPOINT`, `TABLE_NAME`,
`PORT`, `AWS_REGION`.

## Decisões

- `net/http` puro: desde o Go 1.22 o roteador já resolve método e parâmetro de rota.
- O Nginx repassa `/api` para a API, então não foi preciso configurar CORS.
- LocalStack fixado em 4.14.0, pois as versões novas exigem token para subir.
- Meses e horários são considerados em UTC.
- O resumo é calculado na leitura, somando os eventos do mês (valores
  arredondados em 6 casas).
- Mês sem consumo de um developer existente devolve 200 zerado; o 404 fica para
  quem não tem nenhum evento.
- `limit` fora de 1 a 100 devolve 400.
- Todos os campos do evento são obrigatórios, inclusive `cost_usd`.
- A data aceita o formato RFC 3339 (perfil do ISO-8601).

## O que ficou faltando

- Paginação da listagem (`next_token` e "carregar mais").
- Testes de integração do repository com o LocalStack.
- Pipeline de CI, OpenAPI e Makefile.
- Autenticação: hoje qualquer pessoa consulta qualquer developer.

Com mais tempo, começaria pelos testes de integração. Para grandes volumes,
guardaria o total do mês já somado em vez de calcular a cada consulta. Para
dinheiro em produção, usaria inteiros (micro-dólares) no lugar de `float64`.

## Segurança

- Nenhuma credencial real no repositório. Os valores `test` no
  `docker-compose.yml` são fictícios, usados só pelo LocalStack.
- Arquivos `.env`, chaves e credenciais estão no `.gitignore`.
- Erros internos vão para o log; o cliente recebe uma mensagem genérica.
- A API não tem autenticação e as portas são para uso local.

## Uso de IA

Usei o Claude (Anthropic) para interpretar o enunciado e auxiliar na criação da primeira versão completa do projeto
