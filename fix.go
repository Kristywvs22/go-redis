package fix

// IsIdempotent checks if an HTTP method is safe to retry automatically.
// Non-idempotent methods (POST, PATCH) should not be retried without
// explicit user consent to prevent duplicate side effects.
func IsIdempotent(method string) bool {
    switch method {
    case "GET", "HEAD", "OPTIONS", "TRACE", "PUT", "DELETE":
        return true
    default:
        return false
    }
}
