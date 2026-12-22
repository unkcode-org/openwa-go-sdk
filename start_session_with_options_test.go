package openwa

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestStartRequiresExplicitRelink(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "" {
			w.WriteHeader(421)
			return
		}
		if r.URL.RawQuery != "relink=true" || r.Method != "POST" || r.URL.Path != "/api/sessions/session-1/start" {
			t.Error("wrong relink request")
		}
		fmt.Fprint(w, sessionJSON)
	})
	_, err := c.StartSession(context.Background(), "session-1")
	var api *APIError
	if !errors.As(err, &api) || api.StatusCode != 421 {
		t.Fatal(err)
	}
	if _, err = c.StartSessionWithOptions(context.Background(), "session-1", StartSessionOptions{Relink: true}); err != nil {
		t.Fatal(err)
	}
}
