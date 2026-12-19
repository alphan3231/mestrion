package acp

import (
	"context"
	"encoding/json"
	"strings"
)

const ProtocolVersion = 1

// ContentBlock covers the ACP content variants used by this client.
type ContentBlock struct {
	Type     string    `json:"type"`
	Text     string    `json:"text,omitempty"`
	URI      string    `json:"uri,omitempty"`
	Name     string    `json:"name,omitempty"`
	Resource *Resource `json:"resource,omitempty"`
}

type Resource struct {
	URI      string `json:"uri"`
	MimeType string `json:"mimeType,omitempty"`
	Text     string `json:"text"`
}

func TextBlock(s string) ContentBlock { return ContentBlock{Type: "text", Text: s} }

func ResourceBlock(uri, mime, text string) ContentBlock {
	return ContentBlock{Type: "resource", Resource: &Resource{URI: uri, MimeType: mime, Text: text}}
}

type Command struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SelectOption struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

type ConfigOption struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	CurrentValue string         `json:"currentValue"`
	Options      []SelectOption `json:"options"`
}

type PlanEntry struct {
	Content string `json:"content"`
	Status  string `json:"status"`
}

// SessionUpdate is the union of every `session/update` payload. "content" is
// an object for message chunks and an array for tool calls, so it stays raw.
type SessionUpdate struct {
	Kind              string          `json:"sessionUpdate"`
	Content           json.RawMessage `json:"content,omitempty"`
	MessageID         string          `json:"messageId,omitempty"`
	ToolCallID        string          `json:"toolCallId,omitempty"`
	Title             string          `json:"title,omitempty"`
	ToolKind          string          `json:"kind,omitempty"`
	Status            string          `json:"status,omitempty"`
	RawOutput         json.RawMessage `json:"rawOutput,omitempty"`
	AvailableCommands []Command       `json:"availableCommands,omitempty"`
	ConfigOptions     []ConfigOption  `json:"configOptions,omitempty"`
	CurrentModeID     string          `json:"currentModeId,omitempty"`
	Entries           []PlanEntry     `json:"entries,omitempty"`
	Used              int64           `json:"used,omitempty"`
	Size              int64           `json:"size,omitempty"`
}

// Chunk decodes the content of message and thought chunks.
func (u SessionUpdate) Chunk() (ContentBlock, bool) {
	var b ContentBlock
	if len(u.Content) == 0 || u.Content[0] != '{' {
		return b, false
	}
	if err := json.Unmarshal(u.Content, &b); err != nil {
		return b, false
	}
	return b, true
}

// ToolText joins the text parts of a tool call's content array.
func (u SessionUpdate) ToolText() string {
	if len(u.Content) == 0 || u.Content[0] != '[' {
		return ""
	}
	var items []struct {
		Type    string       `json:"type"`
		Content ContentBlock `json:"content"`
	}
	if err := json.Unmarshal(u.Content, &items); err != nil {
		return ""
	}
	var parts []string
	for _, it := range items {
		if it.Type == "content" && it.Content.Text != "" {
			parts = append(parts, it.Content.Text)
		}
	}
	return strings.Join(parts, "\n")
}

type PermissionOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

type PermissionRequest struct {
	SessionID string `json:"sessionId"`
	ToolCall  struct {
		ToolCallID string `json:"toolCallId"`
		Title      string `json:"title"`
		Kind       string `json:"kind"`
	} `json:"toolCall"`
	Options []PermissionOption `json:"options"`
}

type Model struct {
	ModelID string `json:"modelId"`
	Name    string `json:"name"`
}

type Mode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SessionState struct {
	SessionID string `json:"sessionId"`
	Models    *struct {
		AvailableModels []Model `json:"availableModels"`
		CurrentModelID  string  `json:"currentModelId"`
	} `json:"models"`
	Modes *struct {
		CurrentModeID  string `json:"currentModeId"`
		AvailableModes []Mode `json:"availableModes"`
	} `json:"modes"`
}

type SessionInfo struct {
	SessionID string `json:"sessionId"`
	Cwd       string `json:"cwd"`
	Title     string `json:"title"`
	UpdatedAt string `json:"updatedAt"`
}

type PromptResult struct {
	StopReason string `json:"stopReason"`
}

func (c *Client) Initialize(ctx context.Context) error {
	params := map[string]any{
		"protocolVersion": ProtocolVersion,
		"clientCapabilities": map[string]any{
			"fs":       map[string]bool{"readTextFile": false, "writeTextFile": false},
			"terminal": false,
		},
		"clientInfo": map[string]string{"name": "orbita", "version": "0.1.0"},
	}
	return c.Call(ctx, "initialize", params, nil)
}

func (c *Client) NewSession(ctx context.Context, cwd string) (SessionState, error) {
	var s SessionState
	err := c.Call(ctx, "session/new", map[string]any{"cwd": cwd, "mcpServers": []any{}}, &s)
	return s, err
}

// LoadSession replays the session history as session/update events before
// returning.
func (c *Client) LoadSession(ctx context.Context, id, cwd string) (SessionState, error) {
	var s SessionState
	err := c.Call(ctx, "session/load", map[string]any{"sessionId": id, "cwd": cwd, "mcpServers": []any{}}, &s)
	if s.SessionID == "" {
		s.SessionID = id
	}
	return s, err
}

func (c *Client) ListSessions(ctx context.Context) ([]SessionInfo, error) {
	var r struct {
		Sessions []SessionInfo `json:"sessions"`
	}
	err := c.Call(ctx, "session/list", map[string]any{}, &r)
	return r.Sessions, err
}

func (c *Client) SetModel(ctx context.Context, sessionID, modelID string) error {
	return c.Call(ctx, "session/set_model", map[string]string{"sessionId": sessionID, "modelId": modelID}, nil)
}

func (c *Client) SetMode(ctx context.Context, sessionID, modeID string) error {
	return c.Call(ctx, "session/set_mode", map[string]string{"sessionId": sessionID, "modeId": modeID}, nil)
}

func (c *Client) Prompt(ctx context.Context, sessionID string, blocks []ContentBlock) (PromptResult, error) {
	var r PromptResult
	err := c.Call(ctx, "session/prompt", map[string]any{"sessionId": sessionID, "prompt": blocks}, &r)
	return r, err
}

func (c *Client) Cancel(sessionID string) error {
	return c.Notify("session/cancel", map[string]string{"sessionId": sessionID})
}

func (c *Client) SelectPermission(id json.RawMessage, optionID string) error {
	return c.Respond(id, map[string]any{"outcome": map[string]string{"outcome": "selected", "optionId": optionID}})
}

func (c *Client) CancelPermission(id json.RawMessage) error {
	return c.Respond(id, map[string]any{"outcome": map[string]string{"outcome": "cancelled"}})
}
