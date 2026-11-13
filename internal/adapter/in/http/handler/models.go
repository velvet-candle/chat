package handler

import (
	"context"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/convert"
)

// GET /v1/models
func (h Handler) ListModels(context.Context, server.ListModelsRequestObject) (server.ListModelsResponseObject, error) {
	return server.ListModels200JSONResponse{Models: convert.FromModels(h.app.Queries.ListModels.Handle())}, nil
}
