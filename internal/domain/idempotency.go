package domain

import "strings"

func IdempotencyScope(communityID, actorID, operation, key string) string {
	parts := []string{communityID, actorID, operation, key}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, ":")
}
