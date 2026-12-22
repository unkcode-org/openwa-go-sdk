package openwa

import (
	"context"
	"net/http"
	"net/url"
)

type StartSessionOptions struct{ Relink bool }

// StartSessionWithOptions allows explicit fresh QR pairing when credentials are on another node.
func (c *Client) StartSessionWithOptions(ctx context.Context, sessionID string, options StartSessionOptions) (*Session, error) {
	var result sessionResponse
	query := url.Values{}
	if options.Relink {
		query.Set("relink", "true")
	}
	_, err := c.doJSONQuery(ctx, http.MethodPost, []string{"api", "sessions", sessionID, "start"}, query, nil, http.StatusOK, &result)
	if err != nil {
		return nil, err
	}
	return result.session(sessionID)
}
