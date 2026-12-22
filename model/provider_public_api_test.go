package model_test

import (
	"testing"

	"github.com/micro-community/micro/v3/model"
	_ "github.com/micro-community/micro/v3/model/anthropic"
	_ "github.com/micro-community/micro/v3/model/atlascloud"
	_ "github.com/micro-community/micro/v3/model/gemini"
	_ "github.com/micro-community/micro/v3/model/groq"
	_ "github.com/micro-community/micro/v3/model/litellm"
	_ "github.com/micro-community/micro/v3/model/minimax"
	_ "github.com/micro-community/micro/v3/model/mistral"
	_ "github.com/micro-community/micro/v3/model/ollama"
	_ "github.com/micro-community/micro/v3/model/openai"
	_ "github.com/micro-community/micro/v3/model/openrouter"
	_ "github.com/micro-community/micro/v3/model/together"
)

func TestPublicProvidersRegistered(t *testing.T) {
	for _, name := range []string{
		"anthropic", "atlascloud", "gemini", "groq", "litellm", "minimax",
		"mistral", "ollama", "openai", "openrouter", "together",
	} {
		if provider := model.New(name); provider == nil {
			t.Errorf("provider %q is not registered through its public package", name)
		}
	}
}
