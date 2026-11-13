package command

import (
	"context"
	"errors"
	"testing"

	"top1logic/chat/internal/app/agent"
	"top1logic/chat/internal/app/port"
	"top1logic/chat/internal/app/view"
	"top1logic/chat/internal/domain"
)

type memRepo struct {
	convs map[string]domain.Conversation
	msgs  map[string][]domain.Message
}

func newMemRepo() *memRepo {
	return &memRepo{convs: map[string]domain.Conversation{}, msgs: map[string][]domain.Message{}}
}
func (r *memRepo) Create(_ context.Context, title string) (domain.Conversation, error) {
	c := domain.Conversation{ID: "c1", Title: title}
	r.convs[c.ID] = c
	return c, nil
}
func (r *memRepo) Get(_ context.Context, id string) (domain.Conversation, error) {
	c, ok := r.convs[id]
	if !ok {
		return c, domain.ErrNotFound
	}
	return c, nil
}
func (r *memRepo) Messages(_ context.Context, id string) ([]domain.Message, error) {
	return append([]domain.Message{}, r.msgs[id]...), nil
}
func (r *memRepo) Append(_ context.Context, id string, m ...domain.Message) error {
	r.msgs[id] = append(r.msgs[id], m...)
	return nil
}

type oneModel struct{}

func (oneModel) List() []view.Model { return nil }
func (oneModel) Default() string    { return "m" }
func (oneModel) Has(id string) bool { return id == "m" }

type replyLLM struct {
	text string
	err  error
	seen int // số tin trong request
}

func (l *replyLLM) Complete(_ context.Context, req port.LLMRequest, onText func(string) error) (port.LLMResponse, error) {
	l.seen = len(req.Messages)
	if l.err != nil {
		return port.LLMResponse{}, l.err
	}
	_ = onText(l.text)
	return port.LLMResponse{Content: l.text}, nil
}

func handler(repo *memRepo, llm port.LLM) SendMessageHandler {
	return NewSendMessageHandler(repo, oneModel{}, agent.New(llm, agent.NewRegistry(), 3))
}

func TestSendMessageNewConversation(t *testing.T) {
	repo, llm := newMemRepo(), &replyLLM{text: "hello"}
	var events []Event
	err := handler(repo, llm).Handle(context.Background(), SendMessage{Text: "  AAPL?  "}, func(e Event) error { events = append(events, e); return nil })
	if err != nil {
		t.Fatal(err)
	}
	if events[0].Type != EventConversation || events[0].ConversationID != "c1" || events[1].Text != "hello" {
		t.Errorf("events = %+v", events)
	}
	if repo.convs["c1"].Title != "AAPL?" || len(repo.msgs["c1"]) != 2 {
		t.Errorf("stored = %+v / %+v", repo.convs, repo.msgs)
	}
}

func TestSendMessageContinuesConversation(t *testing.T) {
	repo, llm := newMemRepo(), &replyLLM{text: "again"}
	repo.convs["c1"] = domain.Conversation{ID: "c1"}
	repo.msgs["c1"] = []domain.Message{{Role: domain.RoleUser, Content: "q1"}, {Role: domain.RoleAssistant, Content: "a1"}}
	if err := handler(repo, llm).Handle(context.Background(), SendMessage{ConversationID: "c1", Text: "q2"}, func(Event) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if llm.seen != 3 || len(repo.msgs["c1"]) != 4 {
		t.Errorf("llm saw %d msgs, stored %d", llm.seen, len(repo.msgs["c1"]))
	}
}

func TestSendMessageInputErrorsBeforeAnyEvent(t *testing.T) {
	repo := newMemRepo()
	emitted := 0
	emit := func(Event) error { emitted++; return nil }
	h := handler(repo, &replyLLM{})
	for _, cmd := range []SendMessage{{Text: ""}, {Text: "x", Model: "nope"}} {
		if err := h.Handle(context.Background(), cmd, emit); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("%+v: err = %v", cmd, err)
		}
	}
	if err := h.Handle(context.Background(), SendMessage{ConversationID: "missing", Text: "x"}, emit); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("err = %v", err)
	}
	if emitted != 0 {
		t.Errorf("emitted %d events before failing", emitted)
	}
}

func TestSendMessageKeepsUserMessageOnLLMError(t *testing.T) {
	repo := newMemRepo()
	boom := errors.New("llm down")
	err := handler(repo, &replyLLM{err: boom}).Handle(context.Background(), SendMessage{Text: "hi"}, func(Event) error { return nil })
	if !errors.Is(err, boom) || len(repo.msgs["c1"]) != 1 {
		t.Errorf("err=%v stored=%d", err, len(repo.msgs["c1"]))
	}
}
