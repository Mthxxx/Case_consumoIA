package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"ai-usage-tracker/api/internal/service"
)

// Largura fixa, para que a ordem alfabética da sort key seja a ordem do tempo.
const sortableTime = "2006-01-02T15:04:05.000000000Z"

type item struct {
	PK          string  `dynamodbav:"pk"`
	SK          string  `dynamodbav:"sk"`
	EventID     string  `dynamodbav:"event_id"`
	DeveloperID string  `dynamodbav:"developer_id"`
	Tool        string  `dynamodbav:"tool"`
	Quantity    float64 `dynamodbav:"quantity"`
	CostUSD     float64 `dynamodbav:"cost_usd"`
	Timestamp   string  `dynamodbav:"timestamp"`
}

type Dynamo struct {
	client *dynamodb.Client
	table  string
}

func NewDynamo(client *dynamodb.Client, table string) *Dynamo {
	return &Dynamo{client: client, table: table}
}

// Save grava o evento e um item marcador do event_id na mesma transação.
// Se o marcador já existir, nada é gravado.
func (d *Dynamo) Save(ctx context.Context, e service.Event) error {
	timestamp := e.Timestamp.UTC().Format(sortableTime)

	event, err := attributevalue.MarshalMap(item{
		PK:          developerKey(e.DeveloperID),
		SK:          timestamp + "#" + e.EventID,
		EventID:     e.EventID,
		DeveloperID: e.DeveloperID,
		Tool:        e.Tool,
		Quantity:    e.Quantity,
		CostUSD:     e.CostUSD,
		Timestamp:   timestamp,
	})
	if err != nil {
		return fmt.Errorf("converter evento: %w", err)
	}

	marker := map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: "EVENT#" + e.EventID},
		"sk": &types.AttributeValueMemberS{Value: "EVENT"},
	}

	_, err = d.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(d.table),
				Item:                marker,
				ConditionExpression: aws.String("attribute_not_exists(pk)"),
			}},
			{Put: &types.Put{TableName: aws.String(d.table), Item: event}},
		},
	})

	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) && len(canceled.CancellationReasons) > 0 &&
		aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed" {
		return service.ErrDuplicateEvent
	}
	if err != nil {
		return fmt.Errorf("gravar evento: %w", err)
	}
	return nil
}

func (d *Dynamo) ListRecent(ctx context.Context, developerID string, limit int) ([]service.Event, error) {
	out, err := d.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: developerKey(developerID)},
		},
		ScanIndexForward: aws.Bool(false),
		Limit:            aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}
	return toEvents(out.Items)
}

// ListByMonth usa o começo da sort key (AAAA-MM) e percorre todas as páginas,
// porque o DynamoDB devolve no máximo 1 MB por consulta.
func (d *Dynamo) ListByMonth(ctx context.Context, developerID, month string) ([]service.Event, error) {
	paginator := dynamodb.NewQueryPaginator(d.client, &dynamodb.QueryInput{
		TableName:              aws.String(d.table),
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :month)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk":    &types.AttributeValueMemberS{Value: developerKey(developerID)},
			":month": &types.AttributeValueMemberS{Value: month},
		},
	})

	var events []service.Event
	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("consultar mês: %w", err)
		}
		pageEvents, err := toEvents(page.Items)
		if err != nil {
			return nil, err
		}
		events = append(events, pageEvents...)
	}
	return events, nil
}

func (d *Dynamo) Ping(ctx context.Context) error {
	_, err := d.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String(d.table)})
	return err
}

func developerKey(developerID string) string {
	return "DEV#" + developerID
}

func toEvents(raw []map[string]types.AttributeValue) ([]service.Event, error) {
	var items []item
	if err := attributevalue.UnmarshalListOfMaps(raw, &items); err != nil {
		return nil, fmt.Errorf("ler eventos: %w", err)
	}

	events := make([]service.Event, 0, len(items))
	for _, i := range items {
		timestamp, err := time.Parse(sortableTime, i.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("timestamp inválido no evento %s: %w", i.EventID, err)
		}
		events = append(events, service.Event{
			EventID:     i.EventID,
			DeveloperID: i.DeveloperID,
			Tool:        i.Tool,
			Quantity:    i.Quantity,
			CostUSD:     i.CostUSD,
			Timestamp:   timestamp,
		})
	}
	return events, nil
}
