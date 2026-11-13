package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/convert"
	"top1logic/chat/internal/app/command"
	"top1logic/chat/internal/domain"
)

// SendMessage: POST /v1/chat, trả Server-Sent Events. Viết tay vì code sinh không hỗ trợ stream.
//
// Lỗi input (trước event đầu tiên) trả JSON 400/404 như endpoint thường;
// lỗi sau khi đã stream thì gửi event "error" rồi đóng.
func (h Handler) SendMessage(c *gin.Context) {
	var req server.ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, convert.Error("invalid body: "+err.Error()))
		return
	}
	ctx := c.Request.Context()
	started := false
	send := func(event string, data any) error {
		if !started {
			started = true
			c.Header("Content-Type", "text/event-stream")
			c.Header("Cache-Control", "no-cache")
			c.Header("X-Accel-Buffering", "no") // tắt buffer nếu đứng sau nginx
			c.Status(http.StatusOK)
		}
		b, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, b); err != nil {
			return err
		}
		c.Writer.Flush()
		return ctx.Err() // client ngắt thì dừng agent
	}

	err := h.app.Commands.SendMessage.Handle(ctx, convert.ToSendMessageCommand(req), func(e command.Event) error {
		return send(convert.FromEvent(e))
	})
	switch {
	case err == nil:
		_ = send("done", map[string]any{})
	case !started && errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, convert.Error(err.Error()))
	case !started && errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, convert.Error("conversation not found"))
	case ctx.Err() != nil:
		slog.InfoContext(ctx, "chat: client disconnected")
	default:
		slog.ErrorContext(ctx, "chat", "err", err)
		if !started {
			c.JSON(http.StatusInternalServerError, convert.Error(convert.MsgInternal))
			return
		}
		_ = send("error", convert.Error(err.Error()))
	}
}
