package config

import "strings"

// DefaultClaudeConsoleBaseURL is the Claude Console the credit balance is read from.
const DefaultClaudeConsoleBaseURL = "https://platform.claude.com"

// ClaudeConsoleAccount is one Claude Console sign-in whose browser session reads
// the prepaid credit balance of its organizations for GET /v1/claude/credits.
// The Console has no API key for this: its billing page reads the balance with
// the session cookie, so this is the only way to get it programmatically.
type ClaudeConsoleAccount struct {
	// Name identifies the account in the response and in the ?account= filter.
	Name string `yaml:"name" json:"name"`

	// SessionKey is the value of the Console's sessionKey cookie.
	SessionKey string `yaml:"session-key,omitempty" json:"session-key,omitempty"`

	// Cookie, when set, is sent as the whole Cookie header instead of SessionKey.
	Cookie string `yaml:"cookie,omitempty" json:"cookie,omitempty"`

	// OrganizationUUID limits the account to one organization. Empty reads every
	// organization the session belongs to.
	OrganizationUUID string `yaml:"organization-uuid,omitempty" json:"organization-uuid,omitempty"`

	// BaseURL overrides the Console address, DefaultClaudeConsoleBaseURL when empty.
	BaseURL string `yaml:"base-url,omitempty" json:"base-url,omitempty"`
}

// CookieHeader is the Cookie header the account sends, empty when it has no session.
func (a ClaudeConsoleAccount) CookieHeader() string {
	if cookie := strings.TrimSpace(a.Cookie); cookie != "" {
		return cookie
	}
	if key := strings.TrimSpace(a.SessionKey); key != "" {
		return "sessionKey=" + key
	}
	return ""
}

// ConsoleBaseURL is the Console address the account reads from, without a trailing slash.
func (a ClaudeConsoleAccount) ConsoleBaseURL() string {
	if base := strings.TrimRight(strings.TrimSpace(a.BaseURL), "/"); base != "" {
		return base
	}
	return DefaultClaudeConsoleBaseURL
}
