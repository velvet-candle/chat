// Package handler: implement server.StrictServerInterface (sinh từ api/chat/openapi.yaml).
// Mỗi resource một file. /v1/chat (SSE) viết tay ở chat.go.
package handler

import (
	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/app"
)

type Handler struct{ app app.App }

var _ server.StrictServerInterface = Handler{}

func New(a app.App) Handler { return Handler{app: a} }
