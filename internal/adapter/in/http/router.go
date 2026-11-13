// Package http: adapter vào bằng REST + SSE. File này chỉ lắp ráp, đọc là thấy toàn bộ API.
//
//	router.go     engine + middleware + mount các nhóm route
//	handler/      handler theo contract, mỗi resource một file; chat.go (SSE) viết tay
//	sse/          ghi Server-Sent Events
//	convert/      contract ↔ app
//	middleware/   log request, lỗi parse tham số
//	docs/         Swagger UI, /openapi.json
//
// GET / trả UI tạm (chat/web/index.html).
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/docs"
	"top1logic/chat/internal/adapter/in/http/handler"
	"top1logic/chat/internal/adapter/in/http/middleware"
	"top1logic/chat/internal/app"
	"top1logic/chat/web"
)

func NewRouter(a app.App, corsOrigins []string) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLog(), middleware.CORS(corsOrigins))

	h := handler.New(a)
	mountWeb(r)
	mountDocs(r)
	mountAPI(r, h)
	mountChat(r, h)
	return r
}

// mountWeb: GET / (UI tạm)
func mountWeb(r gin.IRouter) {
	r.GET("/", func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", web.Index) })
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
func mountAPI(r gin.IRouter, h handler.Handler) {
	server.RegisterHandlersWithOptions(r,
		server.NewStrictHandler(h, nil),
		server.GinServerOptions{ErrorHandler: middleware.ParamError},
	)
}

// mountChat: POST /v1/chat (SSE). Có trong openapi.yaml nhưng loại khỏi code sinh, handler viết tay.
func mountChat(r gin.IRouter, h handler.Handler) {
	r.POST("/v1/chat", h.SendMessage)
}
