package agent_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/agent"
	"github.com/micro-community/micro/v3/model"
	"github.com/micro-community/micro/v3/registry"
	"github.com/micro-community/micro/v3/store"
)

type agentScriptModel struct {
	opts     model.Options
	generate func(context.Context, *model.Request, ...model.GenerateOption) (*model.Response, error)
}

func (m *agentScriptModel) Init(opts ...model.Option) error {
	for _, opt := range opts {
		opt(&m.opts)
	}
	return nil
}
func (m *agentScriptModel) Options() model.Options { return m.opts }
func (m *agentScriptModel) Generate(ctx context.Context, req *model.Request, opts ...model.GenerateOption) (*model.Response, error) {
	return m.generate(ctx, req, opts...)
}
func (m *agentScriptModel) Stream(context.Context, *model.Request, ...model.GenerateOption) (model.Stream, error) {
	return nil, model.ErrStreamingUnsupported
}
func (m *agentScriptModel) String() string { return "agent-script" }

func registerAgentScriptModel(name string, generate func(*agentScriptModel, context.Context, *model.Request, ...model.GenerateOption) (*model.Response, error)) {
	model.Register(name, func(opts ...model.Option) model.Model {
		m := &agentScriptModel{}
		_ = m.Init(opts...)
		m.generate = func(ctx context.Context, req *model.Request, generateOpts ...model.GenerateOption) (*model.Response, error) {
			return generate(m, ctx, req, generateOpts...)
		}
		return m
	})
}

func TestPublicAgentCheckpointResumeWithoutReplay(t *testing.T) {
	var calls atomic.Int32
	registerAgentScriptModel("public-checkpoint-model", func(_ *agentScriptModel, _ context.Context, _ *model.Request, _ ...model.GenerateOption) (*model.Response, error) {
		calls.Add(1)
		return &model.Response{Answer: "checkpoint reply"}, nil
	})

	st := store.NewMemoryStore()
	newAgent := func() agent.Agent {
		return agent.New(
			agent.Name("public-checkpoint-agent"),
			agent.Provider("public-checkpoint-model"),
			agent.WithRegistry(registry.NewMemoryRegistry()),
			agent.WithStore(st),
			agent.WithCheckpoint(agent.StoreCheckpoint(st, "public-checkpoint-agent")),
		)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := newAgent().Ask(ctx, "persist this run")
	if err != nil {
		t.Fatal(err)
	}
	if resp.RunID == "" || resp.Reply != "checkpoint reply" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	resumed, err := agent.Resume(ctx, newAgent(), resp.RunID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.RunID != resp.RunID || resumed.Reply != resp.Reply {
		t.Fatalf("resumed response = %+v", resumed)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("model calls = %d, completed run was replayed", got)
	}
}

func TestPublicAgentApprovalPauseAndResume(t *testing.T) {
	registerAgentScriptModel("public-approval-model", func(m *agentScriptModel, ctx context.Context, req *model.Request, _ ...model.GenerateOption) (*model.Response, error) {
		for _, message := range req.Messages {
			if strings.Contains(fmt.Sprint(message.Content), "Recorded approval outcome") {
				return &model.Response{Answer: "approval complete"}, nil
			}
		}
		call := model.ToolCall{ID: "call-1", Name: "sensitive_tool", Input: map[string]any{"value": "v6"}}
		result := m.opts.ToolHandler(ctx, call)
		call.Result = result.Content
		return &model.Response{ToolCalls: []model.ToolCall{call}, Answer: result.Content}, nil
	})

	st := store.NewMemoryStore()
	var executions atomic.Int32
	ag := agent.New(
		agent.Name("public-approval-agent"),
		agent.Provider("public-approval-model"),
		agent.WithRegistry(registry.NewMemoryRegistry()),
		agent.WithStore(st),
		agent.WithCheckpoint(agent.StoreCheckpoint(st, "public-approval-agent")),
		agent.WithTool("sensitive_tool", "Requires approval", nil, func(_ context.Context, input map[string]any) (string, error) {
			executions.Add(1)
			return fmt.Sprintf("executed %v", input["value"]), nil
		}),
		agent.WithApproval(func(_ context.Context, call model.ToolCall) (agent.ApprovalDecision, error) {
			if call.Name != "sensitive_tool" {
				return agent.ApprovalDecision{Status: agent.ApprovalApproved}, nil
			}
			return agent.ApprovalDecision{Status: agent.ApprovalPending, ID: "approval-1", Reason: "needs human review"}, nil
		}),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := ag.Ask(ctx, "run the sensitive tool")
	var paused *agent.PausedError
	if !errors.As(err, &paused) {
		t.Fatalf("expected PausedError, got %v", err)
	}
	if paused.Kind != agent.PauseApproval || paused.ApprovalID != "approval-1" || paused.RunID == "" {
		t.Fatalf("unexpected pause: %+v", paused)
	}
	if got := executions.Load(); got != 0 {
		t.Fatalf("tool executed before approval: %d", got)
	}

	resp, err := agent.ResumeApproval(ctx, ag, paused.RunID, paused.ApprovalID, true, "reviewed")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp.Reply, "approval complete") || resp.RunID != paused.RunID {
		t.Fatalf("resume response = %+v", resp)
	}
	if got := executions.Load(); got != 1 {
		t.Fatalf("approved tool executions = %d, want 1", got)
	}
	resumed, err := agent.Resume(ctx, ag, paused.RunID)
	if err != nil || resumed.Reply != resp.Reply {
		t.Fatalf("completed resume = %+v, %v", resumed, err)
	}
	if got := executions.Load(); got != 1 {
		t.Fatalf("completed approval replayed tool: %d", got)
	}
}

func TestPublicAgentStreamAskToolEvents(t *testing.T) {
	registerAgentScriptModel("public-stream-events-model", func(m *agentScriptModel, ctx context.Context, _ *model.Request, opts ...model.GenerateOption) (*model.Response, error) {
		call := model.ToolCall{ID: "stream-call", Name: "stream_tool", Input: map[string]any{}}
		result := m.opts.ToolHandler(ctx, call)
		call.Result = result.Content
		generateOpts := model.NewGenerateOptions(opts...)
		if generateOpts.OnToken != nil {
			generateOpts.OnToken("streamed answer")
		}
		return &model.Response{ToolCalls: []model.ToolCall{call}, Answer: "streamed answer"}, nil
	})

	var executions atomic.Int32
	ag := agent.New(
		agent.Name("public-stream-events-agent"),
		agent.Provider("public-stream-events-model"),
		agent.WithRegistry(registry.NewMemoryRegistry()),
		agent.WithStore(store.NewMemoryStore()),
		agent.WithTool("stream_tool", "Streaming test tool", nil, func(context.Context, map[string]any) (string, error) {
			executions.Add(1)
			return "tool ok", nil
		}),
	)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := agent.StreamAsk(ctx, ag, "stream with a tool")
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()

	seen := map[agent.StreamEventType]bool{}
	var done *agent.Response
	for {
		event, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		seen[event.Type] = true
		if event.Type == agent.StreamEventToolEnd && event.Result.Content != "tool ok" {
			t.Fatalf("tool result = %+v", event.Result)
		}
		if event.Type == agent.StreamEventDone {
			done = event.Response
		}
	}
	for _, kind := range []agent.StreamEventType{agent.StreamEventToolStart, agent.StreamEventToolEnd, agent.StreamEventToken, agent.StreamEventDone} {
		if !seen[kind] {
			t.Fatalf("missing stream event %q: %v", kind, seen)
		}
	}
	if done == nil || !strings.Contains(done.Reply, "streamed answer") {
		t.Fatalf("done response = %+v", done)
	}
	if got := executions.Load(); got != 1 {
		t.Fatalf("tool executions = %d", got)
	}
}

func TestPublicAgentSessionHistoryAndSearch(t *testing.T) {
	registerAgentScriptModel("public-session-model", func(_ *agentScriptModel, _ context.Context, req *model.Request, _ ...model.GenerateOption) (*model.Response, error) {
		return &model.Response{Answer: "reply: " + req.Prompt}, nil
	})
	st := store.NewMemoryStore()
	newAgent := func(session string) agent.Agent {
		return agent.New(
			agent.Name("public-session-agent"),
			agent.Provider("public-session-model"),
			agent.Session(session),
			agent.WithRegistry(registry.NewMemoryRegistry()),
			agent.WithStore(st),
		)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := newAgent("session-one").Ask(ctx, "remember this session"); err != nil {
		t.Fatal(err)
	}
	if _, err := newAgent("session-two").Ask(ctx, "another session"); err != nil {
		t.Fatal(err)
	}

	history, err := agent.LoadHistory(st, "public-session-agent", "session-one")
	if err != nil {
		t.Fatal(err)
	}
	var foundPrompt, foundReply bool
	for _, message := range history {
		content := fmt.Sprint(message.Content)
		foundPrompt = foundPrompt || strings.Contains(content, "remember this session")
		foundReply = foundReply || strings.Contains(content, "reply: remember this session")
	}
	if !foundPrompt || !foundReply {
		t.Fatalf("session history = %+v", history)
	}
	matches, err := agent.SearchHistory(st, "public-session-agent", "session-one", "remember", 10)
	if err != nil || len(matches) == 0 {
		t.Fatalf("history search = %+v, %v", matches, err)
	}
	sessions, err := agent.ListSessions(st, "public-session-agent")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, session := range sessions {
		seen[session.ID] = true
	}
	if !seen["session-one"] || !seen["session-two"] {
		t.Fatalf("sessions = %+v", sessions)
	}
}
