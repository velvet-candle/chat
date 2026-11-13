package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"top1logic/chat/internal/app"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

// --- port giả, đủ để chạy hết đường HTTP → command → agent → tool mà không cần DB, LLM, market.

type memStore struct{ msgs []domain.Message }

func (s *memStore) Create(context.Context, string) (domain.Conversation, error) {
	return domain.Conversation{ID: "11111111-1111-1111-1111-111111111111"}, nil
}
func (s *memStore) Get(_ context.Context, id string) (domain.Conversation, error) {
	return domain.Conversation{}, domain.ErrNotFound
}
func (s *memStore) Messages(context.Context, string) ([]domain.Message, error) { return nil, nil }
func (s *memStore) Append(_ context.Context, _ string, m ...domain.Message) error {
	s.msgs = append(s.msgs, m...)
	return nil
}
func (s *memStore) ListConversations(context.Context, int, int) ([]view.ConversationSummary, error) {
	return nil, nil
}
func (s *memStore) GetConversation(context.Context, string) (view.Conversation, error) {
	return view.Conversation{}, domain.ErrNotFound
}

type catalog struct{}

func (catalog) List() []view.Model { return []view.Model{{ID: "m", Label: "M", Default: true}} }
func (catalog) Default() string    { return "m" }
func (catalog) Has(id string) bool { return id == "m" }

// toolThenAnswer: lượt 1 gọi get_candles, lượt 2 trả lời.
type toolThenAnswer struct{ step int }

func (l *toolThenAnswer) Complete(_ context.Context, _ port.LLMRequest, onText func(string) error) (port.LLMResponse, error) {
	l.step++
	if l.step == 1 {
		return port.LLMResponse{ToolCalls: []domain.ToolCall{{ID: "c1", Name: "get_candles", Arguments: `{"symbol":"AAPL","limit":1}`}}}, nil
	}
	_ = onText("AAPL closed at 10.")
	return port.LLMResponse{Content: "AAPL closed at 10."}, nil
}

type market struct{}

func (market) GetCandles(context.Context, port.CandleQuery) ([]port.Candle, error) {
	return []port.Candle{{Time: time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC), Close: 10}}, nil
}
func (market) ListSeries(context.Context, []string) ([]port.Series, error) { return nil, nil }

func newTestRouter(store *memStore) http.Handler {
	return NewRouter(app.New(app.Deps{
		ConversationReadModel: store, ConversationRepository: store, ModelCatalog: catalog{},
		LLM: &toolThenAnswer{}, MarketData: market{}, AgentMaxSteps: 4,
	}))
}

func post(h http.Handler, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/v1/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	h.ServeHTTP(rec, req)
	return rec
}

func TestChatStreamsEvents(t *testing.T) {
	store := &memStore{}
	rec := post(newTestRouter(store), `{"message":"AAPL?"}`)
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("code=%d ct=%q body=%s", rec.Code, rec.Header().Get("Content-Type"), rec.Body)
	}
	var order []string
	for _, line := range strings.Split(rec.Body.String(), "\n") {
		if ev, ok := strings.CutPrefix(line, "event: "); ok {
			order = append(order, ev)
		}
	}
	if got := strings.Join(order, ","); got != "conversation,tool_call,tool_result,token,done" {
		t.Errorf("events = %s\n%s", got, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"close":10`) {
		t.Errorf("tool result missing candle: %s", rec.Body)
	}
	// user + assistant(tool call) + tool + assistant(answer)
	if len(store.msgs) != 4 {
		t.Errorf("stored %d messages", len(store.msgs))
	}
}

func TestChatInputErrorsAreJSON(t *testing.T) {
	h := newTestRouter(&memStore{})
	cases := map[string]int{
		`{"message":""}`:                 400,
		`{"message":"x","model":"nope"}`: 400,
		`not json`:                       400,
		`{"message":"x","conversation_id":"22222222-2222-2222-2222-222222222222"}`: 404,
	}
	for body, want := range cases {
		rec := post(h, body)
		if rec.Code != want || !strings.Contains(rec.Body.String(), `"error"`) {
			t.Errorf("%s: code=%d body=%s", body, rec.Code, rec.Body)
		}
	}
}

func TestPagesAndModels(t *testing.T) {
	h := newTestRouter(&memStore{})
	for path, want := range map[string]string{"/": "<title>top1logic chat</title>", "/v1/models": `"id":"m"`, "/docs": "swagger-ui"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
}
