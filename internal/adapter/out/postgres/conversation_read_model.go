package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"top1logic/chat/internal/adapter/out/postgres/convert"
	"top1logic/chat/internal/adapter/out/postgres/sqlc"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

var _ port.ConversationReadModel = (*Store)(nil)

func (s *Store) ListConversations(ctx context.Context, limit, offset int) ([]view.ConversationSummary, error) {
	rows, err := s.q.ListConversations(ctx, sqlc.ListConversationsParams{Lim: int32(limit), Off: int32(offset)})
	if err != nil {
		return nil, err
	}
	return convert.ToConversationSummaries(rows), nil
}

func (s *Store) GetConversation(ctx context.Context, id string) (view.Conversation, error) {
	u, err := convert.FromID(id)
	if err != nil {
		return view.Conversation{}, err
	}
	row, err := s.q.GetConversation(ctx, u)
	if errors.Is(err, pgx.ErrNoRows) {
		return view.Conversation{}, fmt.Errorf("%w: conversation %s", domain.ErrNotFound, id)
	}
	if err != nil {
		return view.Conversation{}, err
	}
	msgs, err := s.q.ListMessages(ctx, u)
	if err != nil {
		return view.Conversation{}, err
	}
	out := view.Conversation{ConversationSummary: convert.ToConversationSummary(row), Messages: make([]view.Message, 0, len(msgs))}
	for _, m := range msgs {
		v, err := convert.ToMessageView(m)
		if err != nil {
			return view.Conversation{}, err
		}
		out.Messages = append(out.Messages, v)
	}
	return out, nil
}
