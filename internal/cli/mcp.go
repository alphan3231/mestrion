package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/winstonajr/mestrion/internal/agent"
	"github.com/winstonajr/mestrion/internal/i18n"
)

type doctorMCPConfig struct {
	Path    string           `json:"path"`
	Servers int              `json:"servers"`
	Issues  []doctorMCPIssue `json:"issues,omitempty"`
}

type doctorMCPIssue struct {
	Code    string `json:"code"`
	Server  string `json:"server,omitempty"`
	Message string `json:"message"`
	Hint    string `json:"hint,omitempty"`
}

type mcpServer struct {
	name     string
	command  string
	args     []string
	env      map[string]string
	envVars  []string
	strings  []string
	remote   bool
	disabled bool
}

type jsonNode struct {
	kind byte // 'o' object, 'a' array, 's' string, or scalar
	str  string
	arr  []*jsonNode
	obj  []jsonKV
	dups []string
}

type jsonKV struct {
	key string
	val *jsonNode
}

var envReferencePattern = regexp.MustCompile(`\$\{env:([A-Za-z_][A-Za-z0-9_]*)\}|\$\{([A-Za-z_][A-Za-z0-9_]*)(?::-([^}]*))?\}|\$([A-Za-z_][A-Za-z0-9_]*)`)

func analyzeMCP(home string, profile agent.Profile) []doctorMCPConfig {
	var configs []doctorMCPConfig
	seenNames := map[string]string{}
	for _, rel := range profile.MCPConfigPaths {
		fullPath := filepath.Join(home, filepath.FromSlash(rel))
		data, err := os.ReadFile(fullPath)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		cfg := doctorMCPConfig{Path: rel}
		if err != nil {
			cfg.Issues = append(cfg.Issues, doctorMCPIssue{
				Code:    "invalid_config",
				Message: i18n.F("cannot read MCP config: %v", "não foi possível ler a configuração MCP: %v", err),
				Hint:    i18n.F("Check that %s is readable and rerun %s doctor.", "Verifique se %s pode ser lido e execute %s doctor novamente.", rel, commandName()),
			})
			configs = append(configs, cfg)
			continue
		}
		var servers []mcpServer
		var issues []doctorMCPIssue
		if profile.ID == "codex" || strings.HasSuffix(rel, ".toml") {
			servers, issues = parseCodexMCPConfig(rel, data)
		} else {
			servers, issues = parseJSONMCPConfig(rel, profile.ID, data)
		}
		cfg.Servers = len(servers)
		cfg.Issues = append(cfg.Issues, issues...)
		cfg.Issues = append(cfg.Issues, validateMCPServers(rel, servers)...)
		for _, server := range servers {
			if prev, ok := seenNames[server.name]; ok && prev != rel {
				cfg.Issues = append(cfg.Issues, doctorMCPIssue{
					Code:    "duplicate_server",
					Server:  server.name,
					Message: i18n.F("MCP server %q is also defined in %s", "servidor MCP %q também está definido em %s", server.name, prev),
					Hint:    i18n.F("Keep one definition of %q or rename the servers so names stay unique.", "Mantenha apenas uma definição de %q ou renomeie os servidores para que os nomes sejam únicos.", server.name),
				})
				continue
			}
			if _, ok := seenNames[server.name]; !ok {
				seenNames[server.name] = rel
			}
		}
		configs = append(configs, cfg)
	}
	return configs
}

func parseJSONMCPConfig(rel, agentID string, data []byte) ([]mcpServer, []doctorMCPIssue) {
	if strings.HasSuffix(rel, ".jsonc") {
		data = stripJSONC(data)
	}
	root, err := parseJSONNode(data)
	if err != nil {
		return nil, []doctorMCPIssue{{
			Code:    "invalid_json",
			Message: i18n.F("invalid JSON: %v", "JSON inválido: %v", err),
			Hint:    i18n.F("Fix the JSON syntax in %s (for example, check for missing commas or brackets) and rerun %s doctor.", "Corrija a sintaxe JSON em %s (por exemplo, vírgulas ou colchetes ausentes) e execute %s doctor novamente.", rel, commandName()),
		}}
	}
	if root.kind != 'o' {
		return nil, []doctorMCPIssue{{
			Code:    "invalid_config",
			Message: i18n.T("top-level MCP configuration must be a JSON object", "a configuração MCP de nível superior deve ser um objeto JSON"),
			Hint:    i18n.F("Replace the top-level value in %s with an object.", "Substitua o valor de nível superior em %s por um objeto.", rel),
		}}
	}

	var serverMaps []*jsonNode
	addMap := func(node *jsonNode) {
		if node == nil {
			return
		}
		serverMaps = append(serverMaps, node)
	}
	switch agentID {
	case "claude":
		addMap(jsonObjectField(root, "mcpServers"))
		if projects := jsonObjectField(root, "projects"); projects != nil && projects.kind == 'o' {
			for _, project := range projects.obj {
				if project.val.kind == 'o' {
					addMap(jsonObjectField(project.val, "mcpServers"))
				}
			}
		}
	case "opencode":
		addMap(jsonObjectField(root, "mcp"))
		addMap(jsonObjectField(root, "mcpServers"))
	default:
		addMap(jsonObjectField(root, "mcpServers"))
	}

	var servers []mcpServer
	var issues []doctorMCPIssue
	for _, serverMap := range serverMaps {
		if serverMap.kind != 'o' {
			issues = append(issues, doctorMCPIssue{
				Code:    "invalid_config",
				Message: i18n.T("MCP servers section must be a JSON object", "a seção de servidores MCP deve ser um objeto JSON"),
				Hint:    i18n.F("Use a JSON object mapping server names to server definitions in %s.", "Use um objeto JSON que mapeie nomes de servidores para definições em %s.", rel),
			})
			continue
		}
		reportedDups := map[string]bool{}
		for _, duplicate := range serverMap.dups {
			if reportedDups[duplicate] {
				continue
			}
			reportedDups[duplicate] = true
			issues = append(issues, duplicateServerIssue(duplicate, rel))
		}
		for _, entry := range serverMap.obj {
			server, serverIssues := parseJSONServer(entry.key, entry.val, rel)
			servers = append(servers, server)
			issues = append(issues, serverIssues...)
		}
	}
	return servers, issues
}

func duplicateServerIssue(name, rel string) doctorMCPIssue {
	return doctorMCPIssue{
		Code:    "duplicate_server",
		Server:  name,
		Message: i18n.F("MCP server %q is defined more than once", "servidor MCP %q está definido mais de uma vez", name),
		Hint:    i18n.F("Remove the duplicate server entry in %s.", "Remova a entrada duplicada do servidor em %s.", rel),
	}
}

func parseJSONServer(name string, value *jsonNode, rel string) (mcpServer, []doctorMCPIssue) {
	server := mcpServer{name: name, env: map[string]string{}}
	if value.kind != 'o' {
		return server, []doctorMCPIssue{{
			Code:    "invalid_config",
			Server:  name,
			Message: i18n.F("MCP server %q must be an object", "servidor MCP %q deve ser um objeto", name),
			Hint:    i18n.F("Check the definition of %q in %s.", "Verifique a definição de %q em %s.", name, rel),
		}}
	}
	var issues []doctorMCPIssue
	if command := jsonObjectField(value, "command"); command != nil {
		switch command.kind {
		case 's':
			server.command = command.str
		case 'a':
			for i, element := range command.arr {
				if element.kind != 's' {
					issues = append(issues, doctorMCPIssue{
						Code:    "invalid_config",
						Server:  name,
						Message: i18n.F("MCP server %q command entries must be strings", "os itens de comando do servidor MCP %q devem ser strings", name),
						Hint:    i18n.F("Use a string or an array of strings for command in %s.", "Use uma string ou um array de strings para command em %s.", rel),
					})
					break
				}
				if i == 0 {
					server.command = element.str
				} else {
					server.args = append(server.args, element.str)
				}
			}
		default:
			issues = append(issues, doctorMCPIssue{
				Code:    "invalid_config",
				Server:  name,
				Message: i18n.F("MCP server %q command must be a string or array of strings", "o comando do servidor MCP %q deve ser uma string ou array de strings", name),
				Hint:    i18n.F("Use a string or an array of strings for command in %s.", "Use uma string ou um array de strings para command em %s.", rel),
			})
		}
	}
	if args := jsonObjectField(value, "args"); args != nil && args.kind == 'a' {
		for _, element := range args.arr {
			if element.kind == 's' {
				server.args = append(server.args, element.str)
			}
		}
	}
	for _, field := range []string{"env", "environment"} {
		env := jsonObjectField(value, field)
		if env == nil || env.kind != 'o' {
			continue
		}
		for _, entry := range env.obj {
			if entry.val.kind == 's' {
				server.env[entry.key] = entry.val.str
			}
		}
	}
	for _, field := range []string{"env_vars", "envVars"} {
		envVars := jsonObjectField(value, field)
		if envVars == nil || envVars.kind != 'a' {
			continue
		}
		for _, element := range envVars.arr {
			if element.kind == 's' {
				server.envVars = append(server.envVars, element.str)
			}
		}
	}
	if url := jsonObjectField(value, "url"); url != nil && url.kind == 's' && strings.TrimSpace(url.str) != "" {
		server.remote = true
	}
	for _, field := range []string{"httpUrl", "serverUrl"} {
		if url := jsonObjectField(value, field); url != nil && url.kind == 's' && strings.TrimSpace(url.str) != "" {
			server.remote = true
		}
	}
	if kind := jsonObjectField(value, "type"); kind != nil && kind.kind == 's' && strings.EqualFold(kind.str, "remote") {
		server.remote = true
	}
	if disabled := jsonObjectField(value, "disabled"); disabled != nil && disabled.kind == 'b' && disabled.str == "true" {
		server.disabled = true
	}
	if enabled := jsonObjectField(value, "enabled"); enabled != nil && enabled.kind == 'b' && enabled.str == "false" {
		server.disabled = true
	}
	collectJSONStrings(value, &server.strings)
	return server, issues
}

func jsonObjectField(node *jsonNode, key string) *jsonNode {
	if node == nil || node.kind != 'o' {
		return nil
	}
	var found *jsonNode
	for _, entry := range node.obj {
		if entry.key == key {
			found = entry.val
		}
	}
	return found
}

func collectJSONStrings(node *jsonNode, out *[]string) {
	if node == nil {
		return
	}
	switch node.kind {
	case 's':
		*out = append(*out, node.str)
	case 'a':
		for _, element := range node.arr {
			collectJSONStrings(element, out)
		}
	case 'o':
		for _, entry := range node.obj {
			collectJSONStrings(entry.val, out)
		}
	}
}

func parseJSONNode(data []byte) (*jsonNode, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	node, err := decodeJSONValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, err
		}
		return nil, errors.New(i18n.T("unexpected trailing JSON data", "dados JSON extras no final"))
	}
	return node, nil
}

func decodeJSONValue(decoder *json.Decoder) (*jsonNode, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch value := token.(type) {
	case json.Delim:
		switch value {
		case '{':
			node := &jsonNode{kind: 'o'}
			seen := map[string]bool{}
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, errors.New(i18n.T("expected an object key", "esperada uma chave de objeto"))
				}
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return nil, err
				}
				if seen[key] {
					node.dups = append(node.dups, key)
				} else {
					seen[key] = true
				}
				node.obj = append(node.obj, jsonKV{key: key, val: child})
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return node, nil
		case '[':
			node := &jsonNode{kind: 'a'}
			for decoder.More() {
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return nil, err
				}
				node.arr = append(node.arr, child)
			}
			if _, err := decoder.Token(); err != nil {
				return nil, err
			}
			return node, nil
		default:
			return nil, errors.New(i18n.T("unexpected JSON delimiter", "delimitador JSON inesperado"))
		}
	case string:
		return &jsonNode{kind: 's', str: value}, nil
	case bool:
		return &jsonNode{kind: 'b', str: strconv.FormatBool(value)}, nil
	case json.Number:
		return &jsonNode{kind: 'n', str: value.String()}, nil
	case nil:
		return &jsonNode{kind: 'z'}, nil
	default:
		return &jsonNode{kind: 'n'}, nil
	}
}

func stripJSONC(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	escaped := false
	for i := 0; i < len(data); i++ {
		ch := data[i]
		if inString {
			out = append(out, ch)
			if escaped {
				escaped = false
				continue
			}
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			out = append(out, ch)
			continue
		}
		if ch == '/' && i+1 < len(data) {
			next := data[i+1]
			if next == '/' {
				i += 2
				for i < len(data) && data[i] != '\n' {
					i++
				}
				if i < len(data) {
					out = append(out, data[i])
				}
				continue
			}
			if next == '*' {
				i += 2
				for i+1 < len(data) && (data[i] != '*' || data[i+1] != '/') {
					if data[i] == '\n' {
						out = append(out, '\n')
					}
					i++
				}
				i++
				continue
			}
		}
		out = append(out, ch)
	}
	// Remove trailing commas before a closing object or array.
	var cleaned []byte
	for i := 0; i < len(out); i++ {
		if out[i] == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\n' || out[j] == '\r') {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				continue
			}
		}
		cleaned = append(cleaned, out[i])
	}
	return cleaned
}

func validateMCPServers(rel string, servers []mcpServer) []doctorMCPIssue {
	var issues []doctorMCPIssue
	for _, server := range servers {
		if server.disabled {
			continue
		}
		command := strings.TrimSpace(server.command)
		if command == "" && !server.remote {
			issues = append(issues, doctorMCPIssue{
				Code:    "missing_command",
				Server:  server.name,
				Message: i18n.F("MCP server %q has no command or URL", "servidor MCP %q não tem comando nem URL", server.name),
				Hint:    i18n.F("Add a command or URL for %q in %s, or disable the server.", "Adicione um comando ou URL para %q em %s, ou desative o servidor.", server.name, rel),
			})
		}
		if command != "" {
			if _, err := exec.LookPath(command); err != nil {
				display := safeCommandDisplay(command)
				issues = append(issues, doctorMCPIssue{
					Code:    "command_not_found",
					Server:  server.name,
					Message: i18n.F("MCP server %q command %q was not found on PATH", "o comando %q do servidor MCP %q não foi encontrado no PATH", display, server.name),
					Hint:    i18n.F("Install %s or update the command for %q in %s.", "Instale %s ou atualize o comando de %q em %s.", display, server.name, rel),
				})
			}
		}
		reported := map[string]bool{}
		reportEnv := func(name string) {
			name = strings.TrimSpace(name)
			if name == "" || reported[name] {
				return
			}
			if value, ok := os.LookupEnv(name); ok && strings.TrimSpace(value) != "" {
				return
			}
			reported[name] = true
			issues = append(issues, doctorMCPIssue{
				Code:    "unresolved_env",
				Server:  server.name,
				Message: i18n.F("MCP server %q references unset environment variable %s", "servidor MCP %q referencia a variável de ambiente %s não definida", server.name, name),
				Hint:    i18n.F("Set %s in your shell or remove the reference from %s before starting the agent.", "Defina %s no seu shell ou remova a referência de %s antes de iniciar o agente.", name, rel),
			})
		}
		for _, name := range server.envVars {
			reportEnv(name)
		}
		for _, value := range server.strings {
			for _, name := range envReferences(value) {
				reportEnv(name)
			}
		}
	}
	return issues
}

func safeCommandDisplay(command string) string {
	if fields := strings.Fields(command); len(fields) > 1 {
		return fields[0] + " ..."
	}
	if len(command) > 120 {
		return command[:120] + "..."
	}
	return command
}

func envReferences(value string) []string {
	matches := envReferencePattern.FindAllStringSubmatch(value, -1)
	refs := make([]string, 0, len(matches))
	for _, match := range matches {
		switch {
		case match[1] != "":
			refs = append(refs, match[1])
		case match[2] != "":
			if match[3] == "" {
				refs = append(refs, match[2])
			}
		case match[4] != "":
			refs = append(refs, match[4])
		}
	}
	return refs
}

func parseCodexMCPConfig(rel string, data []byte) ([]mcpServer, []doctorMCPIssue) {
	var servers []mcpServer
	byName := map[string]int{}
	seenBase := map[string]bool{}
	var issues []doctorMCPIssue
	current := -1
	target := ""
	lines := strings.Split(string(data), "\n")

	addIssue := func(code, line, message, hint string) {
		if line != "" {
			message = line + ": " + message
		}
		issues = append(issues, doctorMCPIssue{Code: code, Message: message, Hint: hint})
	}
	ensureServer := func(name string) int {
		if idx, ok := byName[name]; ok {
			return idx
		}
		servers = append(servers, mcpServer{name: name, env: map[string]string{}})
		byName[name] = len(servers) - 1
		return len(servers) - 1
	}

	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		line := strings.TrimSpace(stripTOMLComment(lines[i]))
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "[") {
			path, ok := parseTOMLElementHeader(line)
			if !ok {
				addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
					i18n.T("invalid TOML section header", "cabeçalho de seção TOML inválido"),
					i18n.F("Fix the [section] syntax in %s.", "Corrija a sintaxe da seção [section] em %s.", rel))
				current = -1
				target = ""
				continue
			}
			if len(path) < 2 || path[0] != "mcp_servers" {
				current = -1
				target = ""
				continue
			}
			name := path[1]
			base := len(path) == 2
			if base {
				if seenBase[name] {
					issues = append(issues, duplicateServerIssue(name, rel))
				}
				seenBase[name] = true
				target = "server"
			} else if path[2] == "env" {
				target = "env"
			} else {
				target = "other"
			}
			current = ensureServer(name)
			continue
		}
		if current < 0 || target == "" {
			continue
		}
		statement := line
		for !tomlValueBalanced(statement) && i+1 < len(lines) {
			i++
			next := strings.TrimSpace(stripTOMLComment(lines[i]))
			statement += "\n" + next
		}
		if !tomlValueBalanced(statement) {
			addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
				i18n.T("unterminated array, table, or string", "array, tabela ou string não terminado"),
				i18n.F("Close quotes and brackets in %s before restarting the agent.", "Feche aspas e colchetes em %s antes de reiniciar o agente.", rel))
			continue
		}
		key, valueText, ok := splitTOMLKeyValue(statement)
		if !ok {
			addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
				i18n.T("expected key = value", "esperado chave = valor"),
				i18n.F("Fix the TOML statement in %s.", "Corrija a instrução TOML em %s.", rel))
			continue
		}
		server := &servers[current]
		switch target {
		case "server":
			switch key {
			case "command":
				value, ok := parseTOMLString(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("command must be a string", "command deve ser uma string"),
						i18n.F("Use a quoted command string for %q in %s.", "Use uma string entre aspas para command de %q em %s.", server.name, rel))
					continue
				}
				server.command = value
				server.strings = append(server.strings, value)
			case "url":
				value, ok := parseTOMLString(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("url must be a string", "url deve ser uma string"),
						i18n.F("Use a quoted url string for %q in %s.", "Use uma string entre aspas para url de %q em %s.", server.name, rel))
					continue
				}
				if strings.TrimSpace(value) != "" {
					server.remote = true
				}
				server.strings = append(server.strings, value)
			case "type":
				value, ok := parseTOMLString(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("type must be a string", "type deve ser uma string"),
						i18n.F("Use a quoted type string for %q in %s.", "Use uma string entre aspas para type de %q em %s.", server.name, rel))
					continue
				}
				if strings.EqualFold(value, "remote") {
					server.remote = true
				}
			case "args":
				values, ok := parseTOMLStringArray(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("args must be an array of strings", "args deve ser um array de strings"),
						i18n.F("Use an array of quoted strings for args of %q in %s.", "Use um array de strings entre aspas para args de %q em %s.", server.name, rel))
					continue
				}
				server.args = append(server.args, values...)
				server.strings = append(server.strings, values...)
			case "env_vars":
				values, ok := parseTOMLStringArray(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("env_vars must be an array of strings", "env_vars deve ser um array de strings"),
						i18n.F("Use an array of environment variable names for %q in %s.", "Use um array de nomes de variáveis de ambiente para %q em %s.", server.name, rel))
					continue
				}
				server.envVars = append(server.envVars, values...)
			case "env":
				values, ok := parseTOMLInlineTable(valueText)
				if !ok {
					addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
						i18n.T("env must be an inline table of string values", "env deve ser uma tabela inline de strings"),
						i18n.F("Use env = { \"NAME\" = \"value\" } for %q in %s.", "Use env = { \"NOME\" = \"valor\" } para %q em %s.", server.name, rel))
					continue
				}
				for name, value := range values {
					server.env[name] = value
					server.strings = append(server.strings, value)
				}
			default:
				server.strings = append(server.strings, extractTOMLStrings(valueText)...)
			}
		case "env":
			value, ok := parseTOMLString(valueText)
			if !ok {
				addIssue("invalid_toml", fmt.Sprintf("line %d", lineNo),
					i18n.T("environment values must be strings", "os valores de ambiente devem ser strings"),
					i18n.F("Use quoted string values in [mcp_servers.%s.env] in %s.", "Use valores de string entre aspas em [mcp_servers.%s.env] em %s.", server.name, rel))
				continue
			}
			server.env[key] = value
			server.strings = append(server.strings, value)
		case "other":
			server.strings = append(server.strings, extractTOMLStrings(valueText)...)
			if strings.EqualFold(key, "enabled") && strings.TrimSpace(valueText) == "false" {
				server.disabled = true
			}
		}
	}
	return servers, issues
}

func stripTOMLComment(line string) string {
	inBasic := false
	inLiteral := false
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if inBasic {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inBasic = false
			}
			continue
		}
		if inLiteral {
			if ch == '\'' {
				inLiteral = false
			}
			continue
		}
		switch ch {
		case '#':
			return line[:i]
		case '"':
			inBasic = true
		case '\'':
			inLiteral = true
		}
	}
	return line
}

func parseTOMLElementHeader(line string) ([]string, bool) {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "[[") {
		if !strings.HasSuffix(trimmed, "]]") {
			return nil, false
		}
		trimmed = strings.TrimSpace(trimmed[2 : len(trimmed)-2])
	} else if strings.HasPrefix(trimmed, "[") {
		if !strings.HasSuffix(trimmed, "]") {
			return nil, false
		}
		trimmed = strings.TrimSpace(trimmed[1 : len(trimmed)-1])
	} else {
		return nil, false
	}
	if trimmed == "" {
		return nil, false
	}
	parts, ok := splitTOMLDotted(trimmed)
	if !ok || len(parts) == 0 {
		return nil, false
	}
	return parts, true
}

func splitTOMLDotted(value string) ([]string, bool) {
	var parts []string
	var current strings.Builder
	inBasic := false
	inLiteral := false
	escaped := false
	flush := func() bool {
		part := strings.TrimSpace(current.String())
		current.Reset()
		if part == "" {
			return false
		}
		parsed, ok := parseTOMLKey(part)
		if !ok {
			return false
		}
		parts = append(parts, parsed)
		return true
	}
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if inBasic {
			current.WriteByte(ch)
			if escaped {
				escaped = false
				continue
			}
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inBasic = false
			}
			continue
		}
		if inLiteral {
			current.WriteByte(ch)
			if ch == '\'' {
				inLiteral = false
			}
			continue
		}
		switch ch {
		case '"':
			inBasic = true
			current.WriteByte(ch)
		case '\'':
			inLiteral = true
			current.WriteByte(ch)
		case '.':
			if !flush() {
				return nil, false
			}
		default:
			current.WriteByte(ch)
		}
	}
	if inBasic || inLiteral || !flush() {
		return nil, false
	}
	return parts, true
}

func parseTOMLKey(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	if strings.HasPrefix(raw, "\"") {
		value, err := strconv.Unquote(raw)
		if err != nil {
			return "", false
		}
		return value, true
	}
	if strings.HasPrefix(raw, "'") {
		if len(raw) < 2 || !strings.HasSuffix(raw, "'") {
			return "", false
		}
		return raw[1 : len(raw)-1], true
	}
	for _, ch := range raw {
		if (ch < 'a' || ch > 'z') && (ch < 'A' || ch > 'Z') && (ch < '0' || ch > '9') && ch != '_' && ch != '-' {
			return "", false
		}
	}
	return raw, true
}

func splitTOMLKeyValue(statement string) (string, string, bool) {
	inBasic := false
	inLiteral := false
	escaped := false
	for i := 0; i < len(statement); i++ {
		ch := statement[i]
		if inBasic {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inBasic = false
			}
			continue
		}
		if inLiteral {
			if ch == '\'' {
				inLiteral = false
			}
			continue
		}
		switch ch {
		case '"':
			inBasic = true
		case '\'':
			inLiteral = true
		case '=':
			key, ok := parseTOMLKey(strings.TrimSpace(statement[:i]))
			if !ok {
				return "", "", false
			}
			value := strings.TrimSpace(statement[i+1:])
			if value == "" {
				return "", "", false
			}
			return key, value, true
		}
	}
	return "", "", false
}

func tomlValueBalanced(value string) bool {
	inBasic := false
	inLiteral := false
	escaped := false
	depth := 0
	for i := 0; i < len(value); i++ {
		ch := value[i]
		if inBasic {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inBasic = false
			}
			continue
		}
		if inLiteral {
			if ch == '\'' {
				inLiteral = false
			}
			continue
		}
		switch ch {
		case '"':
			inBasic = true
		case '\'':
			inLiteral = true
		case '[', '{':
			depth++
		case ']', '}':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	return !inBasic && !inLiteral && depth == 0
}

func parseTOMLString(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "\"") {
		parsed, err := strconv.Unquote(value)
		if err != nil {
			return "", false
		}
		return parsed, true
	}
	if strings.HasPrefix(value, "'") {
		if len(value) < 2 || !strings.HasSuffix(value, "'") {
			return "", false
		}
		return value[1 : len(value)-1], true
	}
	return "", false
}

func splitTOMLList(inner string) ([]string, bool) {
	parts := []string{}
	current := strings.Builder{}
	inBasic := false
	inLiteral := false
	escaped := false
	depth := 0
	for i := 0; i < len(inner); i++ {
		ch := inner[i]
		if inBasic {
			current.WriteByte(ch)
			if escaped {
				escaped = false
				continue
			}
			switch ch {
			case '\\':
				escaped = true
			case '"':
				inBasic = false
			}
			continue
		}
		if inLiteral {
			current.WriteByte(ch)
			if ch == '\'' {
				inLiteral = false
			}
			continue
		}
		switch ch {
		case '"':
			inBasic = true
			current.WriteByte(ch)
		case '\'':
			inLiteral = true
			current.WriteByte(ch)
		case '[', '{':
			depth++
			current.WriteByte(ch)
		case ']', '}':
			depth--
			if depth < 0 {
				return nil, false
			}
			current.WriteByte(ch)
		case ',':
			if depth == 0 {
				part := strings.TrimSpace(current.String())
				if part != "" {
					parts = append(parts, part)
				}
				current.Reset()
				continue
			}
			current.WriteByte(ch)
		default:
			current.WriteByte(ch)
		}
	}
	if inBasic || inLiteral || depth != 0 {
		return nil, false
	}
	if tail := strings.TrimSpace(current.String()); tail != "" {
		parts = append(parts, tail)
	}
	return parts, true
}

func parseTOMLStringArray(value string) ([]string, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 2 || !strings.HasPrefix(value, "[") || !strings.HasSuffix(value, "]") {
		return nil, false
	}
	parts, ok := splitTOMLList(value[1 : len(value)-1])
	if !ok {
		return nil, false
	}
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		item, ok := parseTOMLString(part)
		if !ok {
			return nil, false
		}
		values = append(values, item)
	}
	return values, true
}

func parseTOMLInlineTable(value string) (map[string]string, bool) {
	value = strings.TrimSpace(value)
	if len(value) < 2 || !strings.HasPrefix(value, "{") || !strings.HasSuffix(value, "}") {
		return nil, false
	}
	parts, ok := splitTOMLList(value[1 : len(value)-1])
	if !ok {
		return nil, false
	}
	values := map[string]string{}
	for _, part := range parts {
		key, raw, ok := splitTOMLKeyValue(part)
		if !ok {
			return nil, false
		}
		parsed, ok := parseTOMLString(raw)
		if !ok {
			return nil, false
		}
		values[key] = parsed
	}
	return values, true
}

func extractTOMLStrings(value string) []string {
	var out []string
	for _, part := range strings.Split(value, ",") {
		if parsed, ok := parseTOMLString(strings.TrimSpace(part)); ok {
			out = append(out, parsed)
		}
	}
	return out
}
