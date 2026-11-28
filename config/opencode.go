package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// OpencodeCredential is one LLM credential discovered in a local OpenCode
// installation. Provider is the ARTEX provider name understood by
// agent.ConfigFrom ("anthropic", "openai", "openai-responses", "ollama",
// "bedrock-gateway"); Name is the OpenCode provider id (e.g. "verboo",
// "openrouter", "anthropic").
type OpencodeCredential struct {
	Name     string
	Provider string
	BaseURL  string
	APIKey   string
	Model    string
	Source   string
}

// opencodeProviderDefaults maps well-known OpenCode provider ids to the ARTEX
// wire format, the public API root and a fallback model. Providers absent here
// (custom entries in opencode.json) default to the OpenAI-compatible format and
// rely on the configured base URL.
var opencodeProviderDefaults = map[string]struct {
	Format  string
	BaseURL string
	Model   string
}{
	"anthropic":  {"anthropic", "", ""},
	"openai":     {"openai", "", "gpt-4o"},
	"openrouter": {"openai", "https://openrouter.ai/api/v1", ""},
	"google":     {"openai", "https://generativelanguage.googleapis.com/v1beta/openai", "gemini-2.0-flash"},
	"groq":       {"openai", "https://api.groq.com/openai/v1", "llama-3.3-70b-versatile"},
	"deepseek":   {"openai", "https://api.deepseek.com/v1", "deepseek-chat"},
	"xai":        {"openai", "https://api.x.ai/v1", "grok-2-latest"},
	"mistral":    {"openai", "https://api.mistral.ai/v1", "mistral-large-latest"},
	"together":   {"openai", "https://api.together.xyz/v1", ""},
	"cerebras":   {"openai", "https://api.cerebras.ai/v1", ""},
	"fireworks":  {"openai", "https://api.fireworks.ai/inference/v1", ""},
	"perplexity": {"openai", "https://api.perplexity.ai", ""},
	"opencode":   {"openai", "https://opencode.ai/zen/v1", ""},
}

// OpencodeCredentialPaths returns the OpenCode config directory and the auth.json
// path, honouring ARTEX_OPENCODE_DIR / ARTEX_OPENCODE_DATA_DIR /
// ARTEX_OPENCODE_AUTH_FILE for tests and non-standard installs.
func OpencodeCredentialPaths() (configDir, authPath string) {
	configDir = strings.TrimSpace(os.Getenv("ARTEX_OPENCODE_DIR"))
	dataDir := strings.TrimSpace(os.Getenv("ARTEX_OPENCODE_DATA_DIR"))
	if configDir == "" {
		if d, err := os.UserConfigDir(); err == nil {
			configDir = filepath.Join(d, "opencode")
		}
	}
	if dataDir == "" {
		if x := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); x != "" {
			dataDir = filepath.Join(x, "opencode")
		} else if h, err := os.UserHomeDir(); err == nil {
			dataDir = filepath.Join(h, ".local", "share", "opencode")
		}
	}
	authPath = strings.TrimSpace(os.Getenv("ARTEX_OPENCODE_AUTH_FILE"))
	if authPath == "" && dataDir != "" {
		authPath = filepath.Join(dataDir, "auth.json")
	}
	return configDir, authPath
}

// OpencodeCredentials reads the local OpenCode installation and returns usable
// credentials in priority order: providers declared in opencode.json(c) first
// (the operator's explicit endpoint + key + model), then auth.json entries whose
// provider id maps to a known API root. Returns nil when OpenCode is not
// installed or no credential is usable.
func OpencodeCredentials() []OpencodeCredential {
	if isTruthyEnv("ARTEX_OPENCODE_DISABLE") {
		return nil
	}
	dir, authPath := OpencodeCredentialPaths()
	return LoadOpencodeCredentials(dir, authPath)
}

// LoadOpencodeCredentials is OpencodeCredentials with explicit paths, so callers
// and tests can point at a fixture directory.
func LoadOpencodeCredentials(configDir, authPath string) []OpencodeCredential {
	var out []OpencodeCredential
	seen := map[string]int{} // provider id -> index in out

	// opencode.json then opencode.jsonc: the .jsonc overlay wins for the same id.
	for _, name := range []string{"opencode.json", "opencode.jsonc"} {
		if configDir == "" {
			break
		}
		b, err := os.ReadFile(filepath.Join(configDir, name))
		if err != nil {
			continue
		}
		creds := parseOpencodeConfig(b, name)
		for _, c := range creds {
			if i, ok := seen[c.Name]; ok {
				out[i] = c
				continue
			}
			seen[c.Name] = len(out)
			out = append(out, c)
		}
	}

	if authPath != "" {
		if b, err := os.ReadFile(authPath); err == nil {
			for _, c := range parseOpencodeAuth(b) {
				if i, ok := seen[c.Name]; ok {
					if out[i].APIKey == "" {
						out[i].APIKey = c.APIKey
					}
					continue
				}
				seen[c.Name] = len(out)
				out = append(out, c)
			}
		}
	}
	return out
}

type opencodeConfigFile struct {
	Model    string `json:"model"`
	Provider map[string]struct {
		NPM     string `json:"npm"`
		Name    string `json:"name"`
		Options struct {
			BaseURL  string `json:"baseURL"`
			BaseURL2 string `json:"base_url"`
			APIKey   string `json:"apiKey"`
		} `json:"options"`
		Models map[string]json.RawMessage `json:"models"`
	} `json:"provider"`
}

// parseOpencodeConfig extracts provider entries from one opencode.json(c) file.
func parseOpencodeConfig(raw []byte, source string) []OpencodeCredential {
	var f opencodeConfigFile
	if err := json.Unmarshal(stripJSONComments(raw), &f); err != nil {
		return nil
	}
	// The default model may name one provider, e.g. "verboo/deepseek-v4.1-flash".
	defProvider, defModel := splitOpencodeModel(f.Model)

	ids := make([]string, 0, len(f.Provider))
	for id := range f.Provider {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	// Put the provider selected by the top-level "model" first.
	sort.SliceStable(ids, func(i, j int) bool {
		return ids[i] == defProvider && ids[j] != defProvider
	})

	var out []OpencodeCredential
	for _, id := range ids {
		p := f.Provider[id]
		baseURL := interpolateOpencodeEnv(firstNonEmpty(p.Options.BaseURL, p.Options.BaseURL2))
		apiKey := interpolateOpencodeEnv(p.Options.APIKey)

		format := opencodeFormatForNPM(p.NPM)
		if format == "" {
			format = "openai"
		}
		def := opencodeProviderDefaults[id]
		if def.Format != "" && opencodeFormatForNPM(p.NPM) == "" && baseURL == "" {
			// Known provider with no explicit override: use its ARTEX format.
			format = def.Format
		}
		if baseURL == "" {
			baseURL = def.BaseURL
		}
		model := ""
		if id == defProvider {
			model = defModel
		}
		if model == "" {
			model = firstOpencodeModel(p.Models)
		}
		if model == "" {
			model = def.Model
		}
		// Fail closed: a custom provider without an endpoint would otherwise
		// inherit the SDK's public default and receive someone else's key.
		if _, known := opencodeProviderDefaults[id]; !known && baseURL == "" {
			continue
		}
		out = append(out, OpencodeCredential{
			Name:     id,
			Provider: format,
			BaseURL:  baseURL,
			APIKey:   apiKey,
			Model:    model,
			Source:   source,
		})
	}
	return out
}

// parseOpencodeAuth extracts api keys from ~/.local/share/opencode/auth.json.
// The file is a map of provider id to {type, key}; only entries carrying a key
// are returned.
func parseOpencodeAuth(raw []byte) []OpencodeCredential {
	var m map[string]struct {
		Type string `json:"type"`
		Key  string `json:"key"`
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil
	}
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var out []OpencodeCredential
	for _, id := range ids {
		key := strings.TrimSpace(m[id].Key)
		if key == "" {
			continue
		}
		def, known := opencodeProviderDefaults[id]
		if !known {
			// Only providers with a known public API root are usable from
			// auth.json; an unknown id has no endpoint to send the key to.
			continue
		}
		out = append(out, OpencodeCredential{
			Name:     id,
			Provider: def.Format,
			BaseURL:  def.BaseURL,
			APIKey:   key,
			Model:    def.Model,
			Source:   "auth.json",
		})
	}
	return out
}

// opencodeFormatForNPM maps an OpenCode provider's npm SDK package to an ARTEX
// wire format. Empty means "unknown"; callers fall back to the OpenAI-compatible
// format.
func opencodeFormatForNPM(npm string) string {
	n := strings.ToLower(npm)
	switch {
	case strings.Contains(n, "anthropic"):
		return "anthropic"
	case strings.Contains(n, "openai"), strings.Contains(n, "openai-compatible"):
		return "openai"
	case strings.Contains(n, "google"):
		return "openai" // Google's OpenAI-compatible endpoint
	}
	return ""
}

func firstOpencodeModel(models map[string]json.RawMessage) string {
	if len(models) == 0 {
		return ""
	}
	ids := make([]string, 0, len(models))
	for id := range models {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids[0]
}

// splitOpencodeModel splits OpenCode's "<provider>/<model>" default-model string.
func splitOpencodeModel(s string) (provider, model string) {
	s = strings.TrimSpace(s)
	if i := strings.Index(s, "/"); i > 0 {
		return s[:i], s[i+1:]
	}
	return "", ""
}

// interpolateOpencodeEnv resolves the two variable syntaxes OpenCode accepts in
// its config: "{env:NAME}" and "${NAME}".
func interpolateOpencodeEnv(s string) string {
	if s == "" {
		return ""
	}
	for {
		start := strings.Index(s, "{env:")
		if start < 0 {
			break
		}
		end := strings.Index(s[start:], "}")
		if end < 0 {
			break
		}
		end += start
		s = s[:start] + os.Getenv(s[start+5:end]) + s[end+1:]
	}
	for {
		start := strings.Index(s, "${")
		if start < 0 {
			break
		}
		end := strings.Index(s[start:], "}")
		if end < 0 {
			break
		}
		end += start
		s = s[:start] + os.Getenv(s[start+2:end]) + s[end+1:]
	}
	return s
}

// stripJSONComments removes // and /* */ comments while leaving string literals
// intact, so opencode.jsonc parses with encoding/json.
func stripJSONComments(b []byte) []byte {
	out := make([]byte, 0, len(b))
	inStr, esc := false, false
	for i := 0; i < len(b); i++ {
		c := b[i]
		if inStr {
			out = append(out, c)
			if esc {
				esc = false
			} else if c == '\\' {
				esc = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			out = append(out, c)
			continue
		}
		if c == '/' && i+1 < len(b) {
			if b[i+1] == '/' {
				for i < len(b) && b[i] != '\n' {
					i++
				}
				if i < len(b) {
					out = append(out, '\n')
				}
				continue
			}
			if b[i+1] == '*' {
				i += 2
				for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
					i++
				}
				i++
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func isTruthyEnv(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
