package openwa

type CreateSessionInput struct {
	Name     string         `json:"name"`
	Config   *SessionConfig `json:"config,omitempty"`
	ProxyURL string         `json:"proxyUrl,omitempty"`
	// ProxyType is deprecated by OpenWA and ignored; ProxyURL selects the protocol.
	ProxyType ProxyType `json:"proxyType,omitempty"`
}

type SessionConfig struct {
	QuietHours *QuietHours `json:"quietHours,omitempty"`
	// LinkPreview sets the default for text and template sends without a request-level preference.
	LinkPreview          *bool `json:"linkPreview,omitempty"`
	AutoRejectCalls      *bool `json:"autoRejectCalls,omitempty"`
	MaxReconnectAttempts *int  `json:"maxReconnectAttempts,omitempty"`
	ReconnectBaseDelay   *int  `json:"reconnectBaseDelay,omitempty"`
}

type ListSessionsOptions struct {
	Limit  int
	Offset int
	Name   string // Exact, case-sensitive match. Empty omits the filter.
}

// ProxyType is the gateway's per-session egress proxy protocol.
type ProxyType string

const (
	ProxyTypeHTTP   ProxyType = "http"
	ProxyTypeHTTPS  ProxyType = "https"
	ProxyTypeSOCKS4 ProxyType = "socks4"
	ProxyTypeSOCKS5 ProxyType = "socks5"
)
