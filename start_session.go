package openwa

import (
	"context"
)

// StartSession starts an existing session. Inspect EngineLoaded first: a loaded
// engine may be reconnecting. A lifecycle conflict is returned to the caller.
func (c *Client) StartSession(ctx context.Context, sessionID string) (*Session, error) {
	return c.StartSessionWithOptions(ctx, sessionID, StartSessionOptions{})
}
