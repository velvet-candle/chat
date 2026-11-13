// Package docs: Swagger UI và spec đang phục vụ.
package docs

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"top1logic/api/chat/oapigen/server"
)

// Swagger UI tải từ CDN, spec lấy từ bản nhúng trong code sinh (api/market/openapi.yaml).
const swaggerHTML = `<!doctype html>
<html><head><meta charset="utf-8"><title>chat API</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css"></head>
<body><div id="ui"></div>
<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url: "/openapi.json", dom_id: "#ui"});</script>
</body></html>`

// Register gắn /docs và /openapi.json.
func Register(r gin.IRouter) {
	spec, err := server.GetSwagger()
	if err != nil {
		panic(err) // spec nhúng hỏng = lỗi lúc build, dừng luôn
	}
	r.GET("/openapi.json", func(c *gin.Context) { c.JSON(http.StatusOK, spec) })
	r.GET("/docs", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML))
	})
}
