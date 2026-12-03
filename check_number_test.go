package openwa

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

// The REST controller echoes the query; only whatsappId holds WhatsApp's
// resolved destination. Do not derive it from the digits supplied by the caller.
func TestCheckNumberResolvedDestination(t *testing.T) {
	const query = "+54 351 1234567"
	const canonical = "5493511234567@c.us"
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/sessions/session-1/contacts/check/"+query {
			t.Error("lookup query changed")
		}
		json.NewEncoder(w).Encode(map[string]any{"number": query, "exists": true, "whatsappId": canonical})
	})
	result, err := c.CheckNumber(context.Background(), "session-1", query)
	if err != nil {
		t.Fatal(err)
	}
	if result.Number != query || !result.Exists || result.WhatsAppID == nil || *result.WhatsAppID != canonical {
		t.Fatal("canonical destination was not preserved")
	}
}

func TestCheckNumberImpossibleNumberResponse(t *testing.T) {
	// OpenWA 0.35.0 on whatsapp-web.js rejects these without asking WhatsApp.
	for _, number := range []string{"0123456789", "10123456789", "1234", "123456789012345678901"} {
		t.Run(number, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"number": number, "exists": false, "whatsappId": nil})
			})
			result, err := c.CheckNumber(context.Background(), "session-1", number)
			if err != nil || result == nil || result.Exists || result.WhatsAppID != nil {
				t.Fatalf("result=%v err=%v", result, err)
			}
		})
	}
}
