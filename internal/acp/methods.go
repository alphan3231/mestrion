package acp

import (
	"context"
	"encoding/json"

	"github.com/winstonajr/mestrion/internal/version"
)

func (c *Client) Initialize(ctx context.Context) error {
	params := map[string]any{
		"protocolVersion": ProtocolVersion,
		"clientCapabilities": map[string]any{
			"fs":       map[string]bool{"readTextFile": false, "writeTextFile": false},
			"terminal": false,
		},
		"clientInfo": map[string]string{"name": "mestrion", "version": version.Version},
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

// SetConfigOption changes a session config option (model, mode, effort,
// permission settings, ...) for agents that expose their settings as config
// options instead of dedicated set_model/set_mode methods.
func (c *Client) SetConfigOption(ctx context.Context, sessionID, configID, value string) error {
	return c.Call(ctx, "session/set_config_option", map[string]string{"sessionId": sessionID, "configId": configID, "value": value}, nil)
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
