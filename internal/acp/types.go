package acp

import (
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
	Value       string `json:"value"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ConfigOption struct {
	Type         string         `json:"type,omitempty"`
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description,omitempty"`
	Category     string         `json:"category,omitempty"`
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
	ConfigOptions []ConfigOption `json:"configOptions,omitempty"`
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
