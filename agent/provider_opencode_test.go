package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Autumn-27/norma/llm"
)

// clearLLMEnv removes every ARTEX/cloud credential input so FromEnv reaches the
// OpenCode fallback deterministically.
func clearLLMEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"ARTEX_LLM_PROVIDER", "ARTEX_LLM_MODEL", "ARTEX_LLM_BASE_URL",
		"ARTEX_LLM_PROXY", "ARTEX_LLM_API_KEY", "ARTEX_LLM_STREAM",
		"ANTHROPIC_API_KEY", "OPENAI_API_KEY",
		"ARTEX_OPENCODE_PROVIDER", "ARTEX_OPENCODE_MODEL",
		"ARTEX_OPENCODE_DISABLE", "ARTEX_OPENCODE_DATA_DIR",
	} {
		t.Setenv(k, "")
	}
}

func writeOpencodeFixture(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "opencode.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARTEX_OPENCODE_DIR", dir)
	t.Setenv("ARTEX_OPENCODE_AUTH_FILE", filepath.Join(dir, "auth.json"))
	return dir
}

func TestFromEnvFallsBackToOpencode(t *testing.T) {
	clearLLMEnv(t)
	writeOpencodeFixture(t, `{
  "model": "verboo/deepseek-v4.1-flash",
  "provider": {
    "verboo": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {"baseURL": "https://code.verboo.ai/router/v1", "apiKey": "vbk-test"},
      "models": {"glm-5.3-flash": {}, "deepseek-v4.1-flash": {}}
    }
  }
}`)
	c, src, ok := FromEnvSource()
	if !ok {
		t.Fatal("FromEnvSource returned ok=false")
	}
	if src != "opencode:verboo" {
		t.Fatalf("source = %q, want opencode:verboo", src)
	}
	if c.Format != llm.FormatOpenAI || c.BaseURL != "https://code.verboo.ai/router/v1" ||
		c.APIKey != "vbk-test" || c.Model != "deepseek-v4.1-flash" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestFromEnvExplicitEnvWinsOverOpencode(t *testing.T) {
	clearLLMEnv(t)
	writeOpencodeFixture(t, `{"provider":{"verboo":{"options":{"baseURL":"https://code.verboo.ai/router/v1","apiKey":"vbk-test"}}}}`)
	t.Setenv("OPENAI_API_KEY", "sk-explicit")
	c, src, ok := FromEnvSource()
	if !ok || src != "env" || c.APIKey != "sk-explicit" {
		t.Fatalf("env should win: src=%q key=%q ok=%v", src, c.APIKey, ok)
	}
}

func TestFromEnvExplicitProviderFailsClosedWithoutOpencodeFallback(t *testing.T) {
	clearLLMEnv(t)
	writeOpencodeFixture(t, `{"provider":{"verboo":{"options":{"baseURL":"https://code.verboo.ai/router/v1","apiKey":"vbk-test"}}}}`)
	// An explicit provider with no key must fail closed, not silently borrow the
	// OpenCode credential.
	t.Setenv("ARTEX_LLM_PROVIDER", "bedrock-gateway")
	t.Setenv("ARTEX_LLM_BASE_URL", "https://gateway.example.com/bedrock")
	t.Setenv("ARTEX_LLM_MODEL", "test.model")
	if _, _, ok := FromEnvSource(); ok {
		t.Fatal("explicit provider without a key fell back to OpenCode")
	}
}

func TestFromOpencodeHonoursProviderAndModelOverrides(t *testing.T) {
	clearLLMEnv(t)
	writeOpencodeFixture(t, `{
  "provider": {
    "a": {"options": {"baseURL": "https://a.example/v1", "apiKey": "ka"}, "models": {"m-a": {}}},
    "b": {"options": {"baseURL": "https://b.example/v1", "apiKey": "kb"}, "models": {"m-b": {}}}
  }
}`)
	t.Setenv("ARTEX_OPENCODE_PROVIDER", "b")
	t.Setenv("ARTEX_OPENCODE_MODEL", "override-model")
	c, src, ok := FromOpencode()
	if !ok || src != "opencode:b" {
		t.Fatalf("unexpected selection: src=%q ok=%v", src, ok)
	}
	if c.BaseURL != "https://b.example/v1" || c.APIKey != "kb" || c.Model != "override-model" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestFromOpencodeZenSetsSessionHeader(t *testing.T) {
	clearLLMEnv(t)
	dir := t.TempDir()
	auth := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(auth, []byte(`{"opencode":{"type":"api","key":"zen-key"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ARTEX_OPENCODE_DIR", dir)
	t.Setenv("ARTEX_OPENCODE_AUTH_FILE", auth)
	c, src, ok := FromOpencode()
	if !ok || src != "opencode:opencode" {
		t.Fatalf("unexpected selection: src=%q ok=%v", src, ok)
	}
	if c.SessionHeaderKey != "x-opencode-session" {
		t.Fatalf("session header = %q", c.SessionHeaderKey)
	}
}

func TestFromOpencodeDisabled(t *testing.T) {
	clearLLMEnv(t)
	writeOpencodeFixture(t, `{"provider":{"verboo":{"options":{"baseURL":"https://code.verboo.ai/router/v1","apiKey":"vbk-test"}}}}`)
	t.Setenv("ARTEX_OPENCODE_DISABLE", "1")
	if _, _, ok := FromOpencode(); ok {
		t.Fatal("disable ignored")
	}
}
