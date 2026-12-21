package agent_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/agent"
	"github.com/micro-community/micro/v3/model"
	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/store"
)

type publicMockModel struct {
	opts        model.Options
	calls       int
	offeredTool bool
}

func (m *publicMockModel) Init(opts ...model.Option) error {
	for _, o := range opts {
		o(&m.opts)
	}
	return nil
}
func (m *publicMockModel) Options() model.Options { return m.opts }
func (m *publicMockModel) Generate(ctx context.Context, req *model.Request, _ ...model.GenerateOption) (*model.Response, error) {
	m.calls++
	for _, tool := range req.Tools {
		if tool.Name == "public_tool" {
			m.offeredTool = true
		}
	}
	if m.opts.ToolHandler == nil {
		return nil, fmt.Errorf("missing tool handler")
	}
	result := m.opts.ToolHandler(ctx, model.ToolCall{ID: "1", Name: "public_tool", Input: map[string]any{"name": "v6"}})
	return &model.Response{Answer: "final: " + result.Content}, nil
}
func (m *publicMockModel) Stream(context.Context, *model.Request, ...model.GenerateOption) (model.Stream, error) {
	return nil, model.ErrStreamingUnsupported
}
func (m *publicMockModel) String() string { return "public-mock" }

func TestPublicAgentAPI(t *testing.T) {
	var mock *publicMockModel
	model.Register("public-mock", func(opts ...model.Option) model.Model {
		m := &publicMockModel{}
		_ = m.Init(opts...)
		mock = m
		return m
	})

	called := false
	ag := agent.New(
		agent.Name("public-agent"),
		agent.Provider("public-mock"),
		agent.WithRegistry(registry.NewMemoryRegistry()),
		agent.WithStore(store.NewMemoryStore()),
		agent.WithTool("public_tool", "Public test tool", nil, func(ctx context.Context, input map[string]any) (string, error) {
			called = true
			return fmt.Sprintf("hello %v", input["name"]), nil
		}),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := ag.Ask(ctx, "run the tool")
	if err != nil {
		t.Fatalf("ask: %v", err)
	}
	if !called || mock == nil || !mock.offeredTool {
		t.Fatalf("tool was not offered/executed: called=%v mock=%+v", called, mock)
	}
	if !strings.Contains(resp.Reply, "hello v6") {
		t.Fatalf("unexpected reply: %q", resp.Reply)
	}
}
