package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadOpencodeCredentialsFromConfigFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "opencode.json"), `{
  "model": "verboo/deepseek-v4.1-flash",
  "provider": {
    "verboo": {
      "npm": "@ai-sdk/openai-compatible",
      "options": {"baseURL": "https://code.verboo.ai/router/v1", "apiKey": "vbk-test"},
      "models": {"glm-5.3-flash": {}, "deepseek-v4.1-flash": {}, "kimi-k3": {}}
    },
    "anthropic": {
      "npm": "@ai-sdk/anthropic",
      "options": {"apiKey": "sk-ant-test"}
    }
  }
}`)
	creds := LoadOpencodeCredentials(dir, "")
	if len(creds) != 2 {
		t.Fatalf("got %d credentials: %+v", len(creds), creds)
	}
	// The top-level model names verboo, so it must come first with that model.
	if creds[0].Name != "verboo" || creds[0].Provider != "openai" ||
		creds[0].BaseURL != "https://code.verboo.ai/router/v1" ||
		creds[0].APIKey != "vbk-test" || creds[0].Model != "deepseek-v4.1-flash" {
		t.Fatalf("unexpected first credential: %+v", creds[0])
	}
	if creds[1].Name != "anthropic" || creds[1].Provider != "anthropic" || creds[1].APIKey != "sk-ant-test" {
		t.Fatalf("unexpected anthropic credential: %+v", creds[1])
	}
}

func TestLoadOpencodeCredentialsJSONCAndEnvInterpolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MY_OPENCODE_KEY", "key-from-env")
	writeFile(t, filepath.Join(dir, "opencode.jsonc"), `{
  // comments are allowed in .jsonc
  "provider": {
    "custom": {
      "options": {
        "baseURL": "https://gw.example/v1", /* inline */
        "apiKey": "{env:MY_OPENCODE_KEY}"
      },
      "models": {"m1": {}}
    }
  }
}`)
	creds := LoadOpencodeCredentials(dir, "")
	if len(creds) != 1 {
		t.Fatalf("got %d credentials: %+v", len(creds), creds)
	}
	if creds[0].APIKey != "key-from-env" || creds[0].BaseURL != "https://gw.example/v1" || creds[0].Model != "m1" {
		t.Fatalf("unexpected credential: %+v", creds[0])
	}
}

func TestLoadOpencodeCredentialsAuthFile(t *testing.T) {
	dir := t.TempDir()
	auth := filepath.Join(dir, "auth.json")
	writeFile(t, auth, `{"openrouter":{"type":"api","key":"sk-or-test"},"unknown":{"type":"api","key":"k2"},"empty":{"type":"api","key":""}}`)
	creds := LoadOpencodeCredentials("", auth)
	// Unknown provider ids are skipped: there is no endpoint to send the key to.
	if len(creds) != 1 {
		t.Fatalf("got %d credentials: %+v", len(creds), creds)
	}
	if creds[0].Name != "openrouter" || creds[0].BaseURL != "https://openrouter.ai/api/v1" || creds[0].APIKey != "sk-or-test" {
		t.Fatalf("unexpected openrouter credential: %+v", creds[0])
	}
}

func TestLoadOpencodeCredentialsMergesAuthIntoConfigProvider(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "opencode.json"), `{"provider":{"openai":{"npm":"@ai-sdk/openai"}}}`)
	auth := filepath.Join(dir, "auth.json")
	writeFile(t, auth, `{"openai":{"type":"api","key":"sk-openai-test"}}`)
	creds := LoadOpencodeCredentials(dir, auth)
	if len(creds) != 1 {
		t.Fatalf("got %d credentials: %+v", len(creds), creds)
	}
	if creds[0].Name != "openai" || creds[0].APIKey != "sk-openai-test" || creds[0].Provider != "openai" {
		t.Fatalf("unexpected merged credential: %+v", creds[0])
	}
}

func TestLoadOpencodeCredentialsMissing(t *testing.T) {
	if creds := LoadOpencodeCredentials(filepath.Join(t.TempDir(), "nope"), ""); len(creds) != 0 {
		t.Fatalf("expected no credentials, got %+v", creds)
	}
}

func TestOpencodeCredentialsHonoursDisable(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "opencode.json"), `{"provider":{"p":{"options":{"baseURL":"https://x/v1","apiKey":"k"}}}}`)
	t.Setenv("ARTEX_OPENCODE_DIR", dir)
	t.Setenv("ARTEX_OPENCODE_DATA_DIR", dir)
	t.Setenv("ARTEX_OPENCODE_DISABLE", "1")
	if creds := OpencodeCredentials(); len(creds) != 0 {
		t.Fatalf("disable ignored, got %+v", creds)
	}
}
