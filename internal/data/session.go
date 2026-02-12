package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"

	"gitlab.com/wenill/auth-api/internal/biz"
)

type SessionRepo struct {
	rdb *redis.Client
	log *log.Helper
}

func NewSessionRepo(data *Data, logger log.Logger) *SessionRepo {
	var rdb *redis.Client
	if data != nil {
		rdb = data.Redis()
	}
	return &SessionRepo{
		rdb: rdb,
		log: log.NewHelper(log.With(logger, "repo", "session")),
	}
}

func sessionKey(userID string, userKind int32) string {
	return fmt.Sprintf("user_session:%s:%d", userID, userKind)
}

func (r *SessionRepo) Save(ctx context.Context, userID string, userKind int32, data *biz.SessionData, expiration time.Duration) error {
	if r.rdb == nil {
		return nil
	}
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return r.rdb.Set(ctx, sessionKey(userID, userKind), b, expiration).Err()
}

func (r *SessionRepo) Get(ctx context.Context, userID string, userKind int32) (*biz.SessionData, error) {
	if r.rdb == nil {
		return nil, nil
	}
	val, err := r.rdb.Get(ctx, sessionKey(userID, userKind)).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // key not found
		}
		return nil, err
	}
	var data biz.SessionData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (r *SessionRepo) SetDirty(ctx context.Context, userID string, userKind int32) error {
	if r.rdb == nil {
		return nil
	}
	key := sessionKey(userID, userKind)
	val, err := r.rdb.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil // no session, nothing to dirty
		}
		return err
	}

	var data biz.SessionData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return err
	}
	data.Dirty = true
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}

	// Preserve existing TTL
	ttl, err := r.rdb.TTL(ctx, key).Result()
	if err != nil || ttl <= 0 {
		ttl = 30 * 24 * time.Hour // fallback
	}
	return r.rdb.Set(ctx, key, b, ttl).Err()
}

func (r *SessionRepo) Delete(ctx context.Context, userID string, userKind int32) error {
	if r.rdb == nil {
		return nil
	}
	return r.rdb.Del(ctx, sessionKey(userID, userKind)).Err()
}
