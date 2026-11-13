package handler

import (
	"context"
	"errors"
	"log/slog"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/convert"
	"top1logic/chat/internal/domain"
)

// GET /v1/conversations
func (h Handler) ListConversations(ctx context.Context, req server.ListConversationsRequestObject) (server.ListConversationsResponseObject, error) {
	rows, err := h.app.Queries.ListConversations.Handle(ctx, convert.ToListConversationsQuery(req.Params))
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return server.ListConversations400JSONResponse{ErrorJSONResponse: convert.ErrorResponse(err.Error())}, nil
	case err != nil:
		slog.ErrorContext(ctx, "list conversations", "err", err)
		return server.ListConversations500JSONResponse(convert.Error(convert.MsgInternal)), nil
	}
	return server.ListConversations200JSONResponse{Conversations: convert.FromConversationSummaries(rows)}, nil
}

// GET /v1/conversations/{id}
func (h Handler) GetConversation(ctx context.Context, req server.GetConversationRequestObject) (server.GetConversationResponseObject, error) {
	c, err := h.app.Queries.GetConversation.Handle(ctx, req.Id.String())
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return server.GetConversation404JSONResponse{ErrorJSONResponse: convert.ErrorResponse("conversation not found")}, nil
	case err != nil:
		slog.ErrorContext(ctx, "get conversation", "err", err)
		return server.GetConversation500JSONResponse(convert.Error(convert.MsgInternal)), nil
	}
	return server.GetConversation200JSONResponse(convert.FromConversation(c)), nil
}
