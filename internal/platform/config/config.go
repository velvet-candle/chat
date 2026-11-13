// Package config: cấu hình lấy từ env, gom thành struct có kiểu.
package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Log struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`  // debug | info | warn | error
	Format string `env:"LOG_FORMAT" envDefault:"text"` // text | json
}

type DB struct {
	URL      string `env:"DATABASE_URL,required,notEmpty"`
	MaxConns int32  `env:"DB_MAX_CONNS" envDefault:"10"`
}

type HTTP struct {
	Port            string        `env:"PORT" envDefault:"8080"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
	// Origin trình duyệt được gọi API (web React…). "*" = mọi origin. Không dùng cookie/credential,
	// nên origin không khớp danh sách chỉ đơn giản là không thấy response, không có gì để lộ.
	CORSOrigins []string `env:"CORS_ORIGINS" envSeparator:"," envDefault:"*"`
}

type Market struct {
	URL     string        `env:"MARKET_URL,required,notEmpty"`
	Timeout time.Duration `env:"MARKET_TIMEOUT" envDefault:"10s"`
}

type LLM struct {
	Provider string        `env:"LLM_PROVIDER" envDefault:"openai"` // openai | fake (không gọi mạng, để dev/test)
	BaseURL  string        `env:"LLM_BASE_URL"`                     // OpenAI-compatible, ví dụ FreeLLMAPI; bắt buộc khi openai
	APIKey   string        `env:"LLM_API_KEY"`
	Timeout  time.Duration `env:"LLM_TIMEOUT" envDefault:"120s"`
	// Thử lại khi nhà cung cấp báo 429/502/503 (gói free hay bị giới hạn tần suất)
	MaxRetries   int           `env:"LLM_MAX_RETRIES" envDefault:"2"`
	RetryWait    time.Duration `env:"LLM_RETRY_WAIT" envDefault:"3s"`
	MaxRetryWait time.Duration `env:"LLM_MAX_RETRY_WAIT" envDefault:"20s"` // Retry-After dài hơn thì báo lỗi luôn
}

// Agent: giới hạn của harness (xem agent.Limits).
type Agent struct {
	MaxSteps           int           `env:"AGENT_MAX_STEPS" envDefault:"6"` // số lần hỏi LLM tối đa cho một tin nhắn
	ToolTimeout        time.Duration `env:"AGENT_TOOL_TIMEOUT" envDefault:"15s"`
	MaxToolResultBytes int           `env:"AGENT_MAX_TOOL_RESULT_BYTES" envDefault:"32768"`
	MaxHistoryMessages int           `env:"AGENT_MAX_HISTORY" envDefault:"40"`
}

// Chat: binary cmd/chat.
type Chat struct {
	Log    Log
	DB     DB
	HTTP   HTTP
	Market Market
	LLM    LLM
	Agent  Agent
}

// Load đọc env vào struct T, báo lỗi nếu thiếu biến required.
func Load[T any]() (T, error) {
	var c T
	if err := env.Parse(&c); err != nil {
		return c, fmt.Errorf("config: %w", err)
	}
	return c, nil
}
