package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"top1logic/chat/internal/adapter/out/postgres/convert"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/domain"
)

var _ port.ConversationRepository = (*Store)(nil)

func (s *Store) Create(ctx context.Context, title string) (domain.Conversation, error) {
	row, err := s.q.CreateConversation(ctx, title)
	if err != nil {
		return domain.Conversation{}, err
	}
	return convert.ToConversation(row), nil
}

func (s *Store) Get(ctx context.Context, id string) (domain.Conversation, error) {
	u, err := convert.FromID(id)
	if err != nil {
		return domain.Conversation{}, err
	}
	row, err := s.q.GetConversation(ctx, u)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Conversation{}, fmt.Errorf("%w: conversation %s", domain.ErrNotFound, id)
	}
	if err != nil {
		return domain.Conversation{}, err
	}
	return convert.ToConversation(row), nil
}

func (s *Store) Messages(ctx context.Context, conversationID string) ([]domain.Message, error) {
	u, err := convert.FromID(conversationID)
	if err != nil {
		return nil, err
	}
	rows, err := s.q.ListMessages(ctx, u)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Message, 0, len(rows))
	for _, r := range rows {
		m, err := convert.ToMessage(r)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// Append ghi các tin và cập nhật updated_at trong một transaction.
func (s *Store) Append(ctx context.Context, conversationID string, msgs ...domain.Message) error {
	u, err := convert.FromID(conversationID)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		for _, m := range msgs {
			p, err := convert.FromMessage(u, m)
			if err != nil {
				return err
			}
			if err := q.InsertMessage(ctx, p); err != nil {
				return err
			}
		}
		return q.TouchConversation(ctx, u)
	})
}
