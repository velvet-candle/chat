package handler

import (
	"context"

	"top1logic/api/chat/oapigen/server"
)

func (h Handler) Health(context.Context, server.HealthRequestObject) (server.HealthResponseObject, error) {
	return server.Health200TextResponse("ok"), nil
}
