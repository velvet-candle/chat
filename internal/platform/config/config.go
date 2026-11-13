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
}

type Market struct {
	URL     string        `env:"MARKET_URL,required,notEmpty"`
	Timeout time.Duration `env:"MARKET_TIMEOUT" envDefault:"10s"`
}

type LLM struct {
	BaseURL string        `env:"LLM_BASE_URL,required,notEmpty"` // OpenAI-compatible, ví dụ FreeLLMAPI
	APIKey  string        `env:"LLM_API_KEY"`
	Timeout time.Duration `env:"LLM_TIMEOUT" envDefault:"120s"`
}

type Agent struct {
	MaxSteps int `env:"AGENT_MAX_STEPS" envDefault:"6"` // số lần hỏi LLM tối đa cho một tin nhắn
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
