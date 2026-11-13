# chat

Service chatbot của top1logic: nhận câu hỏi, chạy agent loop với LLM, gọi tool để đọc dữ liệu từ `market`, stream câu trả lời qua SSE. Sở hữu database `chat` (hội thoại, tin nhắn).

**Trạng thái:** mới có khung thư mục và `/health` placeholder.

## Dự kiến

| Thành phần | Vai trò |
|---|---|
| `POST /v1/chat` (SSE) | Gửi tin nhắn, nhận token, tool call, tool result theo thời gian thực |
| `app/agent/` | Agent loop + tool registry. Tool `get_candles` gọi `port.MarketData` |
| `app/command/send_message` | Lưu tin nhắn, chạy agent, stream qua callback `emit` |
| `app/query/` | Lấy / liệt kê hội thoại |
| `adapter/out/llm/openai/` | OpenAI-compatible (FreeLLMAPI trên máy). Sau: `anthropic/` |
| `adapter/out/market/` | Bọc client sinh từ `api/market`, map sang type của chat |
| `adapter/out/postgres/` | migrations, queries, sqlc |
| `config/models.yaml` | Danh mục model |
| `web/index.html` | UI tạm để thử |

Luật: `port/llm.go` dùng type trung lập (Message, ToolSpec, ToolCall, StreamDelta), không dùng type của nhà cung cấp. Lưu cả tool call và tool result để dựng lại ngữ cảnh.

## Chạy

Từ workspace `top1logic/`:

```bash
cp chat/.env.example chat/.env
make db
make chat          # http://localhost:8082/health
```

## Cấu hình (env)

| Biến | Ghi chú |
|---|---|
| `DATABASE_URL` | DB `chat`, user `chat` |
| `PORT` | `.env.example` đặt 8082 |
| `MARKET_URL` | URL market API |
| `LLM_BASE_URL`, `LLM_API_KEY` | Endpoint OpenAI-compatible |
| `LOG_LEVEL`, `LOG_FORMAT` | |

Kiến trúc chung: `../docs/architecture.md`.
