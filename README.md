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
| `step` | `{"step"}` | Agent bắt đầu lần hỏi LLM thứ N |
| `token` | `{"text"}` | Từng mảnh câu trả lời |
| `tool_call` | `{"id","name","arguments"}` | Model gọi tool |
| `tool_result` | `{"id","name","content","error"}` | Kết quả tool |
| `usage` | `{"step","prompt_tokens","completion_tokens"}` | Token của bước N |
| `done` | `{}` | Xong, đã lưu |
| `error` | `{"error"}` | Lỗi sau khi đã bắt đầu stream |

Lỗi input (tin rỗng, model lạ, hội thoại không có) trả JSON 400/404 trước khi stream.

## Luồng một tin nhắn

```
POST /v1/chat → handler/chat.go → sse.Writer
  → app/command.SendMessage: kiểm model + tin → tạo/lấy hội thoại → lưu tin user
    → agent.Run (harness, internal/agent):
        mỗi bước: event step → LLM.Complete (stream → event token) → event usage
        có tool call? → Registry chạy tool (timeout, giới hạn cỡ kết quả) → event tool_call/tool_result → bước tiếp
        bước cuối không gửi tool, buộc trả lời bằng chữ; history cũ được cắt theo AGENT_MAX_HISTORY
    → lưu các tin agent sinh ra (assistant + tool) trong một transaction
```

Tool lỗi không làm hỏng lượt: lỗi được gửi lại cho model dưới dạng `{"error": ...}` để nó tự sửa. LLM lỗi thì không lưu dở dang, chỉ giữ tin user. Adapter LLM thử lại khi nhà cung cấp báo 429/502/503 (chưa stream chữ nào).

## Cấu trúc

Khác market (module nghiệp vụ thuần): chat tách riêng **harness** (`agent/`) và **khả năng** (`tools/`) ra khỏi use case.

```
cmd/chat/main.go, wire.go   vòng đời + composition root; LLM_PROVIDER chọn openai | fake
config/models.yaml          danh mục model (+ embed.go)
web/index.html              UI tạm (+ embed.go)
evals/                      kiểm hành vi agent với LLM + market thật
  cases/*.yaml              câu hỏi → tool phải gọi, tham số, ý phải có / không được có
  eval_test.go              runner (build tag eval)
internal/
  domain/                   nghiệp vụ chat, không biết LLM: Conversation, Message, ToolCall
  agent/                    HARNESS thuần Go, chỉ biết LLM + Tool, không biết HTTP/DB/market
    llm.go                  interface LLM + type trung lập (Request, Response, ToolSpec, Usage)
    tool.go                 interface Tool + Registry
    loop.go                 Run: hỏi LLM → chạy tool → lặp
    event.go                step, token, tool_call, tool_result, usage
    context.go              dựng request: system prompt + cắt history
    limits.go               max steps, timeout tool, cỡ kết quả tool, số tin history
    prompts/                system.md + embed
  tools/                    KHẢ NĂNG: get_candles, list_series (implement agent.Tool, chỉ dùng port của app)
  app/                      USE CASE: nối domain + agent + tools
    app.go                  App, Deps, New (dựng Registry từ tools/)
    command/send_message.go
    query/                  conversations.go, models.go
    port/                   conversation_repo.go, market.go, model_catalog.go
    view/
  adapter/
    in/http/                router.go, handler/ (chat.go SSE…), sse/, convert/, middleware/, docs/
    out/llm/openai/         implement agent.LLM (OpenAI-compatible: FreeLLMAPI…), dto/, convert/
    out/llm/fake/           LLM theo kịch bản: test, dev không key; hết kịch bản thì gọi tool đầu rồi tóm tắt
    out/market/             client sinh từ api/market + convert (anti-corruption)
    out/postgres/           migrations, queries, sqlc, convert/, repo + read model
    out/catalog/            models.yaml → port.ModelCatalog
  platform/                 config (env), logging, database, httpserver
```

Import: `adapter` → `app` → (`agent`, `tools`, `domain`); `tools` → `agent` + `app/port`; `agent` → `domain`. Thêm nhà cung cấp LLM (Anthropic…) là thêm `adapter/out/llm/<tên>/` implement `agent.LLM`. Thêm khả năng là thêm một file trong `tools/` rồi đăng ký ở `app.New`.

## Evals

```bash
# cần market + LLM; chat/.env có LLM_API_KEY
set -a; . ./.env; set +a
LLM_BASE_URL=http://localhost:13001/v1 MARKET_URL=http://localhost:8081 go test -tags eval -v ./evals/
EVAL_MODEL=gpt-oss EVAL_CASE=coverage …     # model khác / một case
```

Mỗi case in model, thời gian, số token, các tool đã gọi và câu trả lời. Gói free của FreeLLMAPI hay báo 429: runner nghỉ `EVAL_PAUSE` (5s) giữa các case và chịu chờ lâu hơn chat.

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
| `LLM_PROVIDER` | `openai` | `fake`: không gọi mạng (dev, demo không key) |
| `LLM_BASE_URL` | (bắt buộc khi openai) | Endpoint OpenAI-compatible |
| `LLM_API_KEY` | | |
| `LLM_TIMEOUT` | `120s` | Cả lượt stream |
| `LLM_MAX_RETRIES` / `LLM_RETRY_WAIT` / `LLM_MAX_RETRY_WAIT` | `2` / `3s` / `20s` | Thử lại khi 429/502/503 |
| `AGENT_MAX_STEPS` | `6` | Số lần hỏi LLM cho một tin |
| `AGENT_TOOL_TIMEOUT` | `15s` | Mỗi lần chạy tool |
| `AGENT_MAX_TOOL_RESULT_BYTES` | `32768` | Lớn hơn thì trả lỗi để model xin ít dữ liệu hơn |
| `AGENT_MAX_HISTORY` | `40` | Số tin cũ gửi kèm |
| `LOG_LEVEL`, `LOG_FORMAT` | `info`, `text` | |

## Test

```bash
go test ./...
```

Test thường không cần mạng: domain, harness (`llm/fake`), tool, command (repo trong bộ nhớ), adapter OpenAI (server giả: stream, ghép tool call, usage, retry), và cả đường HTTP → SSE → command → agent → tool. Evals (LLM thật) chạy riêng bằng `-tags eval`.
