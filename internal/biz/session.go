package biz

import (
	"context"
	"time"
)

// SessionData represents the session state stored in Redis.
type SessionData struct {
	RID   string `json:"rid"`
	Dirty bool   `json:"dirty"`
}

// ISessionRepo manages user sessions in Redis.
// Keys follow the pattern: user_session:{user_id}:{user_kind}
type ISessionRepo interface {
	// Save stores or overwrites the session for a user+kind.
	Save(ctx context.Context, userID string, userKind int32, data *SessionData, expiration time.Duration) error

	// Get retrieves the session for a user+kind. Returns nil if not found.
	Get(ctx context.Context, userID string, userKind int32) (*SessionData, error)

	// SetDirty marks the session as dirty (role changed).
	SetDirty(ctx context.Context, userID string, userKind int32) error

	// Delete removes the session for a user+kind.
	Delete(ctx context.Context, userID string, userKind int32) error
}
