package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"top1logic/api/chat/oapigen/server"
	"top1logic/chat/internal/adapter/in/http/convert"
	"top1logic/chat/internal/adapter/in/http/sse"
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
	stream := sse.New(ctx, c.Writer)

	err := h.app.Commands.SendMessage.Handle(ctx, convert.ToSendMessageCommand(req), func(e command.Event) error {
		return stream.Send(convert.FromEvent(e))
	})
	switch {
	case err == nil:
		_ = stream.Send("done", map[string]any{})
	case !stream.Started() && errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, convert.Error(err.Error()))
	case !stream.Started() && errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, convert.Error("conversation not found"))
	case ctx.Err() != nil:
		slog.InfoContext(ctx, "chat: client disconnected")
	default:
		slog.ErrorContext(ctx, "chat", "err", err)
		if !stream.Started() {
			c.JSON(http.StatusInternalServerError, convert.Error(convert.MsgInternal))
			return
		}
		_ = stream.Send("error", convert.Error(err.Error()))
	}
}
