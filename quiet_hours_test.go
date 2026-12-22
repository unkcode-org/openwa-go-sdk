package openwa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestQuietHoursPatch(t *testing.T) {
	for _, tc := range []struct {
		q   *QuietHours
		raw string
	}{
		{nil, "null"}, {&QuietHours{Disabled: true}, "false"}, {&QuietHours{Start: 22, End: 0, TimeZone: "UTC"}, `{"start":22,"end":0,"timeZone":"UTC"}`},
	} {
		c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			var body map[string]json.RawMessage
			if json.NewDecoder(r.Body).Decode(&body) != nil || string(body["quietHours"]) != tc.raw {
				t.Error("wrong quiet hours")
			}
			fmt.Fprintf(w, `{"linkPreview":null,"autoRejectCalls":false,"maxReconnectAttempts":null,"reconnectBaseDelay":5000,"quietHours":%s}`, tc.raw)
		})
		cfg, err := c.UpdateSessionConfig(context.Background(), "session-1", SessionConfigPatch{QuietHours: &ConfigValue[QuietHours]{Value: tc.q}})
		if err != nil || (cfg.QuietHours == nil) != (tc.q == nil) || tc.q != nil && *cfg.QuietHours != *tc.q {
			t.Fatalf("quiet hours round trip failed: %v", err)
		}
	}
}
func TestInvalidQuietHours(t *testing.T) {
	c := testClient(t, func(http.ResponseWriter, *http.Request) { t.Error("invalid window dispatched") })
	for _, q := range []QuietHours{{Start: -1}, {End: 24}, {Start: 3, End: 3}, {Disabled: true, End: 1}, {End: 2, TimeZone: "Local"}} {
		_, err := c.CreateSession(context.Background(), CreateSessionInput{Name: "test-session", Config: &SessionConfig{QuietHours: &q}})
		if !errors.Is(err, ErrInvalidInput) {
			t.Fatal(err)
		}
	}
	for _, raw := range []string{"true", `{"end":1}`, `{"start":0}`, `{"start":1,"end":1}`, `{"start":1,"end":2,"timeZone":null}`} {
		_, err := decodeSessionConfig([]byte(`{"autoRejectCalls":false,"maxReconnectAttempts":null,"reconnectBaseDelay":5000,"quietHours":` + raw + "}"))
		if !errors.Is(err, ErrInvalidResponse) {
			t.Fatal(err)
		}
	}
}
