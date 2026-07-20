// command_classification.go
package redis

import "strings"

// IsIdempotent checks if the given command is idempotent.
func IsIdempotent(cmd string) bool {
    // List of idempotent commands
    idempotentCommands := map[string]struct{}{
        "GET":    {},
        "SET":    {}, // Assuming SET without modifiers like NX, XX
        "EXISTS": {},
        // Add other idempotent commands here
    }

    return _, ok := idempotentCommands[strings.ToUpper(cmd)]
}
