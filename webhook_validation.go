package openwa

import (
	"unicode/utf8"
)

func validWebhookOptions(events []string, secret string, retryCount *int) bool {
	if events != nil && (len(events) == 0 || len(events) > 28) {
		return false
	}
	for _, event := range events {
		switch event {
		case "message.received",
			"message.sent",
			"message.ack",
			"message.receipt",
			"message.failed",
			"message.revoked",
			"message.reaction",
			"message.edited",
			"status.received",
			"session.status",
			"session.qr",
			"session.authenticated",
			"session.disconnected",
			"session.reconnect_loop",
			"session.restriction",
			"presence.update",
			"event.response",
			"poll.vote",
			"chat.update",
			"group.join",
			"group.leave",
			"group.update",
			"group.join_request",
			"call.received",
			"call.accepted",
			"call.rejected",
			"call.missed",
			"*":
		default:
			return false
		}
	}
	if secret != "" && (!utf8.ValidString(secret) || utf8.RuneCountInString(secret) < 16 || utf8.RuneCountInString(secret) > 255) {
		return false
	}
	return retryCount == nil || (*retryCount >= 0 && *retryCount <= 5)
}
