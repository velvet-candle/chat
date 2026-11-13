// Package http: adapter vào bằng REST + SSE. File này chỉ lắp ráp, đọc là thấy toàn bộ API.
//
//	router.go     engine + middleware + mount các nhóm route
//	handler/      handler theo contract, mỗi resource một file; chat.go (SSE) viết tay
//	convert/      contract ↔ app
//	middleware/   log request, lỗi parse tham số
//	docs/         Swagger UI, /openapi.json
package http

import (
	"github.com/gin-gonic/gin"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/docs"
	"top1logic/chat/internal/adapter/in/http/handler"
	"top1logic/chat/internal/adapter/in/http/middleware"
	"top1logic/chat/internal/app"
)

func NewRouter(a app.App) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLog())

	h := handler.New(a)
	mountDocs(r)
	mountAPI(r, h)
	return r
}

// mountDocs: GET /docs, GET /openapi.json
func mountDocs(r gin.IRouter) {
	docs.Register(r)
}

// mountAPI: route theo contract (sinh từ openapi.yaml)
//
//	GET  /health
//	GET  /v1/models
//	GET  /v1/conversations
//	GET  /v1/conversations/{id}
//	POST /v1/chat            (SSE, viết tay, bước 3e)
func mountAPI(r gin.IRouter, h handler.Handler) {
	server.RegisterHandlersWithOptions(r,
		server.NewStrictHandler(h, nil),
		server.GinServerOptions{ErrorHandler: middleware.ParamError},
	)
}
