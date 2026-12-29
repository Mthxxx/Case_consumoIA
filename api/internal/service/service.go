package service

import (
	"context"
	"errors"
	"time"
)

var (
	ErrDuplicateEvent    = errors.New("evento já registrado")
	ErrDeveloperNotFound = errors.New("developer sem eventos registrados")
)

// Repository é o que o serviço precisa do banco de dados.
type Repository interface {
	Save(ctx context.Context, event Event) error
	ListRecent(ctx context.Context, developerID string, limit int) ([]Event, error)
	ListByMonth(ctx context.Context, developerID, month string) ([]Event, error)
	Ping(ctx context.Context) error
}

type Service struct {
	repo Repository
}

func New(repo Repository) *Service {
	return &Service{repo: repo}
}

// Create valida e grava o evento. Os erros de validação voltam separados
// do erro de infraestrutura.
func (s *Service) Create(ctx context.Context, in EventInput) (Event, []FieldError, error) {
	event, fieldErrors := Validate(in, time.Now())
	if len(fieldErrors) > 0 {
		return Event{}, fieldErrors, nil
	}
	return event, nil, s.repo.Save(ctx, event)
}

func (s *Service) ListEvents(ctx context.Context, developerID string, limit int) ([]Event, error) {
	events, err := s.repo.ListRecent(ctx, developerID, limit)
	if err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, ErrDeveloperNotFound
	}
	return events, nil
}

// Summary devolve o resumo zerado quando o developer existe, mas não usou
// nada no mês. Só é "não encontrado" quem não tem nenhum evento.
func (s *Service) Summary(ctx context.Context, developerID, month string) (Summary, error) {
	events, err := s.repo.ListByMonth(ctx, developerID, month)
	if err != nil {
		return Summary{}, err
	}
	if len(events) == 0 {
		if _, err := s.ListEvents(ctx, developerID, 1); err != nil {
			return Summary{}, err
		}
	}
	return BuildSummary(developerID, month, events), nil
}

func (s *Service) Health(ctx context.Context) error {
	return s.repo.Ping(ctx)
}
