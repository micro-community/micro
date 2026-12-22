package agent_test

import (
	"testing"

	"github.com/micro-community/micro/v3/model"
)

func TestPublicAgentRegistersBuiltinProviders(t *testing.T) {
	for _, name := range []string{"anthropic", "ollama", "openai"} {
		if provider := model.New(name); provider == nil {
			t.Errorf("provider %q is not registered by the public agent package", name)
		}
	}
}
