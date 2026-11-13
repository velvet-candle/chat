package agent

import "time"

// Limits: giới hạn để một tin nhắn không chạy mãi hay làm tràn ngữ cảnh.
type Limits struct {
	MaxSteps           int           // số lần hỏi LLM tối đa; lần cuối không gửi tool, buộc trả lời bằng chữ
	ToolTimeout        time.Duration // mỗi lần chạy tool
	MaxToolResultBytes int           // kết quả lớn hơn thì trả lỗi cho model để nó xin ít dữ liệu hơn
	MaxHistoryMessages int           // số tin cũ tối đa gửi kèm (không tính tin của lượt hiện tại)
}

var DefaultLimits = Limits{
	MaxSteps:           6,
	ToolTimeout:        15 * time.Second,
	MaxToolResultBytes: 32 << 10,
	MaxHistoryMessages: 40,
}

// withDefaults: trường bằng 0 lấy giá trị mặc định.
func (l Limits) withDefaults() Limits {
	if l.MaxSteps <= 0 {
		l.MaxSteps = DefaultLimits.MaxSteps
	}
	if l.ToolTimeout <= 0 {
		l.ToolTimeout = DefaultLimits.ToolTimeout
	}
	if l.MaxToolResultBytes <= 0 {
		l.MaxToolResultBytes = DefaultLimits.MaxToolResultBytes
	}
	if l.MaxHistoryMessages <= 0 {
		l.MaxHistoryMessages = DefaultLimits.MaxHistoryMessages
	}
	return l
}
