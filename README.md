# chat

Chatbot của top1logic trên dữ liệu thị trường. Nhận câu hỏi, chạy agent loop với LLM, gọi tool đọc dữ liệu từ `market`, stream câu trả lời qua SSE. Sở hữu database `chat` (hội thoại, tin nhắn).

Contract: `api/chat/openapi.yaml`. Kiến trúc chung: `../docs/architecture.md`.

## API

| Method | Path | Mô tả |
|---|---|---|
| GET | `/` | UI tạm để thử (`web/index.html`) |
| GET | `/docs`, `/openapi.json` | Swagger UI, spec |
| GET | `/health` | |
| GET | `/v1/models` | Model được chọn (từ `config/models.yaml`) |
| GET | `/v1/conversations?limit=&offset=` | Hội thoại, mới cập nhật trước |
| GET | `/v1/conversations/{id}` | Hội thoại + mọi tin (kèm tool call, tool result) |
| POST | `/v1/chat` | Gửi tin, trả `text/event-stream` |

`POST /v1/chat` nhận `{"message", "conversation_id"?, "model"?}` và stream các event:

| Event | Data | Khi nào |
|---|---|---|
| `conversation` | `{"id"}` | Đầu tiên; id mới nếu không gửi `conversation_id` |
| `token` | `{"text"}` | Từng mảnh câu trả lời |
| `tool_call` | `{"id","name","arguments"}` | Model gọi tool |
| `tool_result` | `{"id","name","content","error"}` | Kết quả tool |
| `done` | `{}` | Xong, đã lưu |
| `error` | `{"error"}` | Lỗi sau khi đã bắt đầu stream |

Lỗi input (tin rỗng, model lạ, hội thoại không có) trả JSON 400/404 trước khi stream.

## Luồng một tin nhắn

```
POST /v1/chat → handler/chat.go (SSE)
  → command.SendMessage: kiểm model + tin → tạo/lấy hội thoại → lưu tin user
    → agent.Run (tối đa AGENT_MAX_STEPS lần hỏi LLM):
        port.LLM.Complete (stream chữ → event token)
        có tool call? → registry chạy tool → event tool_call/tool_result → hỏi lại
        lần cuối không gửi tool, buộc trả lời bằng chữ
    → lưu các tin agent sinh ra (assistant + tool) trong một transaction
```

Tool lỗi không làm hỏng lượt: lỗi được gửi lại cho model dưới dạng `{"error": ...}` để nó tự sửa. LLM lỗi thì không lưu dở dang, chỉ giữ tin user.

## Cấu trúc

```
cmd/chat/main.go, wire.go   vòng đời + composition root (như market)
config/models.yaml          danh mục model, nhúng vào binary
web/index.html              UI tạm, nhúng vào binary
internal/
  domain/                   Conversation, Message (user/assistant/tool, ToolCall), luật tạo tin, tiêu đề
  app/
    command/send_message    lưu tin + chạy agent, tiến trình qua emit
    query/                  ListConversations, GetConversation, ListModels
    agent/                  vòng lặp, Registry tool, Event, prompts/system.md
    agent/tools/            get_candles, list_series (chỉ dùng port.MarketData)
    port/                   ConversationRepository/ReadModel, LLM, MarketData, ModelCatalog
    view/                   struct phẳng phía đọc
  adapter/
    in/http/                router.go, handler/ (chat.go = SSE viết tay), convert/, middleware/, docs/
    out/postgres/           migrations, queries, sqlc, convert/, repo + read model
    out/llm/openai/         OpenAI-compatible: stream, ghép tool call từ nhiều mảnh; dto/, convert/
    out/market/             bọc client sinh từ api/market, convert/ sang type của chat
    out/catalog/            đọc models.yaml
  platform/                 config (env), logging, database, httpserver
```

`port/llm.go` dùng type trung lập (`LLMRequest`, `ToolSpec`, `domain.ToolCall`); thêm nhà cung cấp khác (Anthropic…) là thêm một adapter cạnh `llm/openai/`.

## Chạy

```bash
cp chat/.env.example chat/.env      # điền LLM_API_KEY
docker compose up -d --build db market ingest chat
# http://localhost:8082/        UI thử
# http://localhost:8082/docs    Swagger
```

Trong compose, chat vào network `freellmapi_default` để gọi FreeLLMAPI (chỉ mở cổng ở 127.0.0.1 của máy). Chạy ngoài Docker: `make db`, `make market`, `make chat` (dùng `LLM_BASE_URL=http://localhost:13001/v1`).

## Cấu hình (env)

| Biến | Mặc định | Ghi chú |
|---|---|---|
| `DATABASE_URL` | (bắt buộc) | DB `chat`, user `chat` |
| `PORT` | `8080` | `.env.example` đặt 8082 |
| `MARKET_URL` | (bắt buộc) | |
| `MARKET_TIMEOUT` | `10s` | |
| `LLM_BASE_URL` | (bắt buộc) | Endpoint OpenAI-compatible |
| `LLM_API_KEY` | | |
| `LLM_TIMEOUT` | `120s` | Cả lượt stream |
| `AGENT_MAX_STEPS` | `6` | |
| `LOG_LEVEL`, `LOG_FORMAT` | `info`, `text` | |

## Test

```bash
go test ./...
```

Có test cho domain, agent (LLM giả), tool, command (repo trong bộ nhớ), adapter OpenAI (server giả stream), và cả đường HTTP → SSE → command → agent → tool với port giả.
