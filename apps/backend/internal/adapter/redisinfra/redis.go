package redisinfra

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/fahmialfareza/sewa-motor-app/apps/backend/internal/observability"
	"github.com/google/uuid"
	nrredis "github.com/newrelic/go-agent/v3/integrations/nrredis-v9"
	"github.com/redis/go-redis/v9"
)

// keyPrefix namespaces every key this service writes to Redis.
const keyPrefix = "telomoyo-pos:"

type Cache struct {
	client *redis.Client
	ttl    time.Duration
}

func New(rawURL string, ttl time.Duration) (*Cache, error) {
	options, err := redis.ParseURL(rawURL)
	if err != nil {
		return nil, fmt.Errorf("parse REDIS_URL: %w", err)
	}
	// Serverless Redis (e.g. Railway) can sleep through cold starts; explicit
	// dial and retry budgets give a waking instance time to come up. Callers
	// already treat Redis errors as cache-miss/allow, so PostgreSQL stays the
	// source of truth while Redis is unreachable.
	options.DialTimeout = 5 * time.Second
	options.ReadTimeout = 3 * time.Second
	options.WriteTimeout = 3 * time.Second
	options.MaxRetries = 5
	options.MinRetryBackoff = 200 * time.Millisecond
	options.MaxRetryBackoff = 2 * time.Second
	// Without this, go-redis ignores context deadlines on socket reads and
	// writes and waits the full Read/WriteTimeout, so the 500ms session-cache
	// cap only bounded dialing, not a connected-but-silent Redis.
	options.ContextTimeoutEnabled = true
	client := redis.NewClient(options)
	instrumentClient(client, options)
	return &Cache{client: client, ttl: ttl}, nil
}

func instrumentClient(client *redis.Client, options *redis.Options) {
	client.AddHook(newRedisDatastoreHook(options))
}

func newRedisDatastoreHook(options *redis.Options) redis.Hook {
	// nrredis defaults leave Redis keys out of telemetry. Session-index hashes
	// and rate-limit identifiers must stay private, matching pgx query-arg exclusion.
	return nrredis.NewHook(options)
}

func (c *Cache) Close() error { return c.client.Close() }

func (c *Cache) Ping(ctx context.Context) error {
	defer observability.StartSegment(ctx, "Redis.Ping")()
	err := c.client.Ping(ctx).Err()
	if err != nil {
		observability.NoticeError(ctx, err, "ping Redis")
	}
	return err
}

// sessionCacheTimeout caps each session-index call. The index is only an
// optimisation: every request re-checks the session in PostgreSQL, so a slow
// or sleeping Redis should fall back fast instead of spending the client's
// cold-start retry budget on every authenticated request.
const sessionCacheTimeout = 500 * time.Millisecond

// reportSessionCacheError reports a session-index failure. Hitting
// sessionCacheTimeout is the designed fallback while the serverless Redis
// wakes from sleep (the request continues against PostgreSQL), so it is
// logged as a warning instead of a New Relic error; anything else is a real
// failure and is reported.
func reportSessionCacheError(ctx context.Context, err error, operation string) {
	if !isSessionCacheTimeout(err) {
		observability.NoticeError(ctx, err, operation)
		return
	}
	observability.Logger().
		WithContext(ctx).
		WithFields(observability.DataScopeLogFields(ctx)).
		WithError(err).
		WithField("operation", operation).
		Warn("Redis session cache timed out; falling back to PostgreSQL")
}

func isSessionCacheTimeout(err error) bool {
	return errors.Is(err, context.DeadlineExceeded)
}

func (c *Cache) Get(ctx context.Context, tokenHash []byte) (uuid.UUID, bool) {
	defer observability.StartSegment(ctx, "Redis.GetSession")()
	ctx, cancel := context.WithTimeout(ctx, sessionCacheTimeout)
	defer cancel()
	value, err := c.client.Get(ctx, c.key(tokenHash)).Result()
	if err != nil {
		if err != redis.Nil {
			reportSessionCacheError(ctx, err, "get Redis session")
		}
		return uuid.Nil, false
	}
	id, err := uuid.Parse(value)
	if err != nil {
		observability.NoticeError(ctx, err, "parse Redis session")
	}
	return id, err == nil
}

func (c *Cache) Set(ctx context.Context, tokenHash []byte, sessionID uuid.UUID) {
	defer observability.StartSegment(ctx, "Redis.SetSession")()
	ctx, cancel := context.WithTimeout(ctx, sessionCacheTimeout)
	defer cancel()
	if err := c.client.Set(ctx, c.key(tokenHash), sessionID.String(), c.ttl).Err(); err != nil {
		reportSessionCacheError(ctx, err, "set Redis session")
	}
}

func (c *Cache) Delete(ctx context.Context, tokenHash []byte) {
	defer observability.StartSegment(ctx, "Redis.DeleteSession")()
	ctx, cancel := context.WithTimeout(ctx, sessionCacheTimeout)
	defer cancel()
	if err := c.client.Del(ctx, c.key(tokenHash)).Err(); err != nil {
		reportSessionCacheError(ctx, err, "delete Redis session")
	}
}

func (c *Cache) key(tokenHash []byte) string {
	return keyPrefix + "session-index:" + hex.EncodeToString(tokenHash)
}

func (c *Cache) Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	defer observability.StartSegment(ctx, "Redis.AllowRateLimit")()
	redisKey := keyPrefix + "rate:" + key
	// Increment and set the expiry in one atomic script. With separate INCR and
	// EXPIRE calls, a failed EXPIRE left a counter with no TTL that locked the
	// key out until someone deleted it by hand.
	count, err := rateLimitScript.Run(ctx, c.client, []string{redisKey}, window.Milliseconds()).Int64()
	if err != nil {
		observability.NoticeError(ctx, err, "increment Redis rate limit")
		return true, err
	}
	return count <= int64(limit), nil
}

var rateLimitScript = redis.NewScript(`
local count = redis.call("INCR", KEYS[1])
if count == 1 or redis.call("PTTL", KEYS[1]) < 0 then
  redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return count
`)

type Noop struct{}

func (Noop) Get(ctx context.Context, _ []byte) (uuid.UUID, bool) {
	defer observability.StartSegment(ctx, "Redis.Noop.GetSession")()
	return uuid.Nil, false
}
func (Noop) Set(ctx context.Context, _ []byte, _ uuid.UUID) {
	defer observability.StartSegment(ctx, "Redis.Noop.SetSession")()
}
func (Noop) Delete(ctx context.Context, _ []byte) {
	defer observability.StartSegment(ctx, "Redis.Noop.DeleteSession")()
}
func (Noop) Allow(ctx context.Context, _ string, _ int, _ time.Duration) (bool, error) {
	defer observability.StartSegment(ctx, "Redis.Noop.AllowRateLimit")()
	return true, nil
}
