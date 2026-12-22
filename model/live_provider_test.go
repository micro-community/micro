package model_test

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/micro-community/micro/v3/model"
)

func TestLiveProviderGenerate(t *testing.T) {
	providerName := os.Getenv("MICRO_TEST_LIVE_PROVIDER")
	modelName := os.Getenv("MICRO_TEST_LIVE_MODEL")
	if providerName == "" || modelName == "" {
		t.Skip("set MICRO_TEST_LIVE_PROVIDER and MICRO_TEST_LIVE_MODEL to enable live provider testing")
	}
	opts := []model.Option{
		model.WithModel(modelName),
		model.WithMaxTokens(16),
	}
	if key := os.Getenv("MICRO_TEST_LIVE_API_KEY"); key != "" {
		opts = append(opts, model.WithAPIKey(key))
	}
	if baseURL := os.Getenv("MICRO_TEST_LIVE_BASE_URL"); baseURL != "" {
		opts = append(opts, model.WithBaseURL(baseURL))
	}
	provider := model.New(providerName, opts...)
	if provider == nil {
		t.Fatalf("provider %q is not registered", providerName)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	response, err := provider.Generate(ctx, &model.Request{Prompt: "Reply with exactly: ok"})
	if err != nil {
		t.Fatal(err)
	}
	if response == nil || strings.TrimSpace(response.Reply+response.Answer) == "" {
		t.Fatalf("empty live response: %+v", response)
	}
}
