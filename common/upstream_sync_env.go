package common

import (
	"strings"
	"time"
)

// Upstream channel sync is configured only via environment variables.
var (
	UpstreamSyncEnabled       bool
	UpstreamHome              string
	UpstreamAccessToken       string
	UpstreamUserID            int
	UpstreamChannelNamePrefix string
	UpstreamChannelNameSuffix string
	UpstreamSyncInterval      time.Duration
	UpstreamSyncMaxAttempts   int
)

func InitUpstreamSyncEnv() {
	UpstreamSyncEnabled = GetEnvOrDefaultBool("UPSTREAM_SYNC_ENABLED", false)
	UpstreamHome = strings.TrimRight(strings.TrimSpace(GetEnvOrDefaultString("UPSTREAM_HOME", "")), "/")
	UpstreamAccessToken = strings.TrimSpace(GetEnvOrDefaultString("UPSTREAM_ACCESS_TOKEN", ""))
	UpstreamUserID = GetEnvOrDefault("UPSTREAM_USER_ID", 0)
	UpstreamChannelNamePrefix = GetEnvOrDefaultString("UPSTREAM_CHANNEL_NAME_PREFIX", "")
	UpstreamChannelNameSuffix = GetEnvOrDefaultString("UPSTREAM_CHANNEL_NAME_SUFFIX", "")
	sec := GetEnvOrDefault("UPSTREAM_SYNC_INTERVAL_SEC", 300)
	if sec < 30 {
		sec = 30
	}
	UpstreamSyncInterval = time.Duration(sec) * time.Second
	UpstreamSyncMaxAttempts = GetEnvOrDefault("UPSTREAM_SYNC_MAX_ATTEMPTS", 10)
	if UpstreamSyncMaxAttempts < 1 {
		UpstreamSyncMaxAttempts = 10
	}
}

// FormatUpstreamChannelName builds the upstream channel display name.
// Prefix/suffix keep intentional internal spaces; only the local name and final edges are trimmed.
func FormatUpstreamChannelName(localName string) string {
	return strings.TrimSpace(UpstreamChannelNamePrefix + strings.TrimSpace(localName) + UpstreamChannelNameSuffix)
}

// UpstreamSyncConfigured reports whether sync can run (enabled + home + access token).
func UpstreamSyncConfigured() bool {
	return UpstreamSyncEnabled && UpstreamHome != "" && UpstreamAccessToken != ""
}
