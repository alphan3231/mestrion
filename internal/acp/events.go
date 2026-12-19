package acp

import "encoding/json"

// Event is anything the agent pushes to the client: UpdateEvent,
// PermissionEvent or ExitEvent.
type Event any

type UpdateEvent struct {
	SessionID string
	Update    SessionUpdate
}

type PermissionEvent struct {
	ID     json.RawMessage
	Params PermissionRequest
}

type ExitEvent struct{ Err error }
