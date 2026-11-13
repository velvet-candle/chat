package agent

import (
	"time"

	"top1logic/chat/internal/agent/prompts"
	"top1logic/chat/internal/domain"
)

// buildRequest: system prompt + history đã cắt + các tin của lượt hiện tại.
// withTools=false ở bước cuối để buộc model trả lời bằng chữ.
func buildRequest(model string, now time.Time, history, turn []domain.Message, tools []ToolSpec, lim Limits, withTools bool) Request {
	msgs := make([]domain.Message, 0, len(history)+len(turn))
	msgs = append(msgs, trimHistory(history, lim.MaxHistoryMessages)...)
	msgs = append(msgs, turn...)
	req := Request{Model: model, System: prompts.System(now), Messages: msgs}
	if withTools {
		req.Tools = tools
	}
	return req
}

// trimHistory giữ max tin cuối, rồi bỏ các tin đầu không đứng một mình được:
// tin tool mà assistant gọi nó đã bị cắt, hoặc assistant còn chờ kết quả tool.
// Kết quả luôn bắt đầu bằng tin user để model thấy một lượt hỏi đáp trọn vẹn.
func trimHistory(history []domain.Message, max int) []domain.Message {
	if max <= 0 || len(history) <= max {
		return history
	}
	h := history[len(history)-max:]
	for len(h) > 0 && h[0].Role != domain.RoleUser {
		h = h[1:]
	}
	return h
}
