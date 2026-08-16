package domain

import "strings"

func IdempotencyScope(communityID, actorID, operation, key string) string {
	return strings.TrimSpace(key)
}
