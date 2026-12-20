package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/winstonajr/mestrion/internal/agent"
)

func writeMCPFile(t *testing.T, home, rel, content string) {
	t.Helper()
	full := filepath.Join(home, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func mcpIssueCodes(cfg doctorMCPConfig) map[string]bool {
	codes := map[string]bool{}
	for _, issue := range cfg.Issues {
		codes[issue.Code] = true
	}
	return codes
}

func mcpIssueText(cfg doctorMCPConfig) string {
	var b strings.Builder
	for _, issue := range cfg.Issues {
		b.WriteString(issue.Code + " " + issue.Server + " " + issue.Message + " " + issue.Hint + "\n")
	}
	return b.String()
}

func TestAnalyzeMCPValidJSONAndTOMLConfigs(t *testing.T) {
	t.Setenv("MESTRION_LANG", "en")
	t.Setenv("MESTRION_MCP_TOKEN", "set-in-environment")
	home := t.TempDir()
	command, err := json.Marshal(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}

	claudeConfig := `{
  "mcpServers": {
    "local": {
      "command": ` + string(command) + `,
      "args": ["--flag"],
      "env": {"TOKEN": "${MESTRION_MCP_TOKEN}", "STATIC": "secret-literal-value"},
      "env_vars": ["MESTRION_MCP_TOKEN"]
    },
    "remote": {
      "url": "https://example.invalid/mcp",
      "headers": {"Authorization": "Bearer ${MESTRION_MCP_TOKEN}"}
    }
  },
  "projects": {
    "/repo": {
      "mcpServers": {
        "project-local": {"command": ` + string(command) + `}
      }
    }
  }
}`
	writeMCPFile(t, home, ".claude.json", claudeConfig)
	claudeConfigs := analyzeMCP(home, agent.Claude())
	if len(claudeConfigs) != 1 {
		t.Fatalf("Claude configs = %+v", claudeConfigs)
	}
	if claudeConfigs[0].Path != ".claude.json" || claudeConfigs[0].Servers != 3 || len(claudeConfigs[0].Issues) != 0 {
		t.Fatalf("Claude MCP config = %+v", claudeConfigs[0])
	}

	codexConfig := `
model = "test"
[mcp_servers.fs]
command = ` + string(command) + `
args = ["-y", "server"]
env = { "TOKEN" = "${MESTRION_MCP_TOKEN}", "STATIC" = "secret-literal-value" }

[mcp_servers.other]
command = ` + string(command) + `

[mcp_servers.other.env]
TOKEN = "${MESTRION_MCP_TOKEN}"
`
	writeMCPFile(t, home, ".codex/config.toml", codexConfig)
	codexConfigs := analyzeMCP(home, agent.Codex())
	if len(codexConfigs) != 1 || codexConfigs[0].Servers != 2 || len(codexConfigs[0].Issues) != 0 {
		t.Fatalf("Codex MCP config = %+v", codexConfigs)
	}

	opencodeConfig := `{
  "mcp": {
    "local": {
      "type": "local",
      "command": [` + string(command) + `, "acp"],
      "environment": {"TOKEN": "${MESTRION_MCP_TOKEN}"}
    },
    "remote": {"type": "remote", "url": "https://example.invalid/mcp"}
  }
}`
	writeMCPFile(t, home, ".config/opencode/opencode.json", opencodeConfig)
	opencodeConfigs := analyzeMCP(home, agent.OpenCode())
	if len(opencodeConfigs) != 1 || opencodeConfigs[0].Servers != 2 || len(opencodeConfigs[0].Issues) != 0 {
		t.Fatalf("OpenCode MCP config = %+v", opencodeConfigs)
	}

	writeMCPFile(t, home, ".config/opencode/opencode.jsonc", `{
  // JSONC comments and trailing commas are accepted.
  "mcp": {
    "jsonc-local": {"type": "local", "command": [`+string(command)+`],},
  },
}`)
	jsoncConfigs := analyzeMCP(home, agent.OpenCode())
	if len(jsoncConfigs) != 2 || len(jsoncConfigs[1].Issues) != 0 {
		t.Fatalf("OpenCode JSONC MCP config = %+v", jsoncConfigs)
	}
}

func TestAnalyzeMCPReportsInvalidConfigWithoutSecrets(t *testing.T) {
	t.Setenv("MESTRION_LANG", "en")
	home := t.TempDir()
	writeMCPFile(t, home, ".gemini/settings.json", `{
  "mcpServers": {
    "broken": {"command": "missing", "env": {"API_TOKEN": "super-secret-token-value"}}
`)
	configs := analyzeMCP(home, agent.Gemini())
	if len(configs) != 1 || len(configs[0].Issues) == 0 {
		t.Fatalf("Gemini MCP configs = %+v", configs)
	}
	codes := mcpIssueCodes(configs[0])
	if !codes["invalid_json"] {
		t.Fatalf("Gemini issue codes = %v; config = %+v", codes, configs[0])
	}
	text := mcpIssueText(configs[0])
	if !strings.Contains(text, ".gemini/settings.json") || !strings.Contains(text, "Fix the JSON syntax") {
		t.Fatalf("invalid JSON report lacks path or hint: %q", text)
	}
	if strings.Contains(text, "super-secret-token-value") {
		t.Fatalf("invalid JSON report leaked a secret value: %q", text)
	}

	writeMCPFile(t, home, ".codex/config.toml", `
[mcp_servers.bad]
command = "mestrion-mcp-missing-binary-xyz"
env = { "API_TOKEN" = "super-secret-token-value" }
this line is malformed
`)
	codexConfigs := analyzeMCP(home, agent.Codex())
	if len(codexConfigs) != 1 {
		t.Fatalf("Codex configs = %+v", codexConfigs)
	}
	if codes := mcpIssueCodes(codexConfigs[0]); !codes["invalid_toml"] {
		t.Fatalf("Codex issue codes = %v; config = %+v", codes, codexConfigs[0])
	}
	text = mcpIssueText(codexConfigs[0])
	if !strings.Contains(text, ".codex/config.toml") || !strings.Contains(text, "line 5") {
		t.Fatalf("invalid TOML report lacks path or line: %q", text)
	}
	if strings.Contains(text, "super-secret-token-value") {
		t.Fatalf("invalid TOML report leaked a secret value: %q", text)
	}
}

func TestAnalyzeMCPReportsBrokenServersAndDuplicates(t *testing.T) {
	t.Setenv("MESTRION_LANG", "en")
	t.Setenv("MESTRION_MCP_MISSING_ENV_XYZ", "")
	t.Setenv("MESTRION_MCP_MISSING_ENV_SECOND", "")
	home := t.TempDir()
	command, err := json.Marshal(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	config := `{
  "mcpServers": {
    "missing-binary": {"command": "mestrion-mcp-missing-binary-xyz", "env": {"API_TOKEN": "super-secret-token-value"}},
    "no-command": {},
    "missing-env": {
      "command": ` + string(command) + `,
      "args": ["--token=super-secret-token-value"],
      "env": {"TOKEN": "${MESTRION_MCP_MISSING_ENV_XYZ}", "LITERAL": "super-secret-token-value"},
      "env_vars": ["MESTRION_MCP_MISSING_ENV_SECOND"]
    },
    "disabled": {"command": "mestrion-mcp-missing-disabled", "disabled": true}
  }
}`
	writeMCPFile(t, home, ".copilot/mcp-config.json", config)
	configs := analyzeMCP(home, agent.Copilot())
	if len(configs) != 1 {
		t.Fatalf("Copilot MCP configs = %+v", configs)
	}
	codes := mcpIssueCodes(configs[0])
	for _, want := range []string{"command_not_found", "missing_command", "unresolved_env"} {
		if !codes[want] {
			t.Errorf("Copilot issue codes = %v; missing %s in %+v", codes, want, configs[0].Issues)
		}
	}
	text := mcpIssueText(configs[0])
	for _, want := range []string{"missing-binary", "no-command", "MESTRION_MCP_MISSING_ENV_XYZ", "MESTRION_MCP_MISSING_ENV_SECOND"} {
		if !strings.Contains(text, want) {
			t.Errorf("Copilot issues missing %q: %s", want, text)
		}
	}
	if strings.Contains(text, "disabled") {
		t.Errorf("disabled server should not be validated: %s", text)
	}
	if strings.Contains(text, "super-secret-token-value") {
		t.Errorf("Copilot report leaked a secret value: %s", text)
	}
	for _, issue := range configs[0].Issues {
		if issue.Code == "command_not_found" && !strings.Contains(issue.Hint, ".copilot/mcp-config.json") {
			t.Errorf("command_not_found hint lacks config path: %+v", issue)
		}
	}

	duplicate := `{"mcpServers":{"dup":{"command":` + string(command) + `},"dup":{"command":` + string(command) + `}}}`
	writeMCPFile(t, home, ".claude.json", duplicate)
	writeMCPFile(t, home, ".mcp.json", `{"mcpServers":{"dup":{"command":`+string(command)+`}}}`)
	claudeConfigs := analyzeMCP(home, agent.Claude())
	if len(claudeConfigs) != 2 {
		t.Fatalf("Claude MCP configs = %+v", claudeConfigs)
	}
	if codes := mcpIssueCodes(claudeConfigs[0]); !codes["duplicate_server"] {
		t.Fatalf(".claude.json duplicate codes = %v; issues = %+v", codes, claudeConfigs[0].Issues)
	}
	if codes := mcpIssueCodes(claudeConfigs[1]); !codes["duplicate_server"] {
		t.Fatalf(".mcp.json cross-file duplicate codes = %v; issues = %+v", codes, claudeConfigs[1].Issues)
	}
	if text := mcpIssueText(claudeConfigs[1]); !strings.Contains(text, ".claude.json") {
		t.Fatalf("cross-file duplicate does not mention the other config: %q", text)
	}
}

func TestAnalyzeMCPCodexDuplicatesAndEnvTable(t *testing.T) {
	t.Setenv("MESTRION_LANG", "en")
	t.Setenv("MESTRION_MCP_MISSING_ENV_XYZ", "")
	home := t.TempDir()
	config := `
[mcp_servers.dup]
command = "mestrion-mcp-missing-binary-xyz"

[mcp_servers.dup]
command = "mestrion-mcp-missing-binary-xyz"

[mcp_servers.envonly]
command = "mestrion-mcp-missing-binary-xyz"

[mcp_servers.envonly.env]
TOKEN = "${MESTRION_MCP_MISSING_ENV_XYZ}"
`
	writeMCPFile(t, home, ".codex/config.toml", config)
	configs := analyzeMCP(home, agent.Codex())
	if len(configs) != 1 {
		t.Fatalf("Codex MCP configs = %+v", configs)
	}
	codes := mcpIssueCodes(configs[0])
	for _, want := range []string{"duplicate_server", "unresolved_env", "command_not_found"} {
		if !codes[want] {
			t.Errorf("Codex issue codes = %v; missing %s in %+v", codes, want, configs[0].Issues)
		}
	}
	if text := mcpIssueText(configs[0]); !strings.Contains(text, "MESTRION_MCP_MISSING_ENV_XYZ") {
		t.Fatalf("Codex report does not mention unresolved env: %s", text)
	}
}

func TestDoctorMCPReportIsRedactedAndReadOnly(t *testing.T) {
	t.Setenv("MESTRION_LANG", "en")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("MESTRION_MCP_MISSING_ENV_XYZ", "")
	t.Setenv("PATH", t.TempDir())
	command, err := json.Marshal(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	config := `{"mcpServers":{"broken":{"command":` + string(command) + `,"env":{"TOKEN":"${MESTRION_MCP_MISSING_ENV_XYZ}","LITERAL":"super-secret-token-value"}}}}`
	writeMCPFile(t, home, ".claude.json", config)
	before, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		t.Fatal(err)
	}

	var out, errOut bytes.Buffer
	if err := Run(context.Background(), []string{"doctor", "--json"}, &out, &errOut); err != nil {
		t.Fatalf("doctor --json: %v", err)
	}
	if strings.Contains(out.String(), "super-secret-token-value") {
		t.Fatalf("doctor --json leaked a secret: %s", out.String())
	}
	var report doctorReport
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON report: %v\n%s", err, out.String())
	}
	found := false
	for _, item := range report.Agents {
		if item.ID != "claude" {
			continue
		}
		found = true
		if len(item.MCPConfigs) != 1 || item.MCPConfigs[0].Path != ".claude.json" {
			t.Fatalf("Claude MCP configs = %+v", item.MCPConfigs)
		}
		if !mcpIssueCodes(item.MCPConfigs[0])["unresolved_env"] {
			t.Fatalf("Claude MCP issues = %+v", item.MCPConfigs[0].Issues)
		}
	}
	if !found {
		t.Fatalf("doctor report omitted Claude: %+v", report.Agents)
	}

	out.Reset()
	if err := Run(context.Background(), []string{"doctor"}, &out, &errOut); err != nil {
		t.Fatalf("doctor: %v", err)
	}
	human := out.String()
	if !strings.Contains(human, "MCP config .claude.json") || !strings.Contains(human, "MESTRION_MCP_MISSING_ENV_XYZ") || !strings.Contains(human, "fix:") {
		t.Fatalf("human doctor report missing MCP details: %s", human)
	}
	if strings.Contains(human, "super-secret-token-value") {
		t.Fatalf("human doctor report leaked a secret: %s", human)
	}
	after, err := os.ReadFile(filepath.Join(home, ".claude.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("doctor modified the MCP configuration file")
	}
}

func TestEnvReferences(t *testing.T) {
	got := envReferences(`Bearer ${TOKEN}; ${env:SECOND}; ${THIRD:-fallback}; $FOURTH`)
	want := []string{"TOKEN", "SECOND", "FOURTH"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("envReferences() = %v, want %v", got, want)
	}
}
