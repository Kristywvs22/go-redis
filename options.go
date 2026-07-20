package redis

// Options keeps the settings to configure redis client.
type Options struct {
	// ... existing fields ...
	RetryWithNonIdempotent bool
}

// ClusterOptions keeps the settings to configure redis cluster client.
type ClusterOptions struct {
	// ... existing fields ...
	RetryWithNonIdempotent bool
}

// RingOptions keeps the settings to configure redis ring client.
type RingOptions struct {
	// ... existing fields ...
	RetryWithNonIdempotent bool
}
