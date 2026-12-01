package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/cifo-monitoring/backend/pkg/apperror"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// RateLimiter struct
type RateLimiter struct {
	redis  *redis.Client
	logger *slog.Logger
}

// NewRateLimiter creates limiter
func NewRateLimiter(r *redis.Client, l *slog.Logger) *RateLimiter {
	return &RateLimiter{
		redis:  r,
		logger: l,
	}
}

// LimitIP limits by ip
func (rl *RateLimiter) LimitIP(limit int, window time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if rl.redis == nil {
				return next(c)
			}

			if c.Request().Method == http.MethodOptions {
				return next(c)
			}

			path := c.Path()
			if path == "/healthz" || path == "/readyz" || path == "/metrics" || path == "/ws" {
				return next(c)
			}

			ip := c.RealIP()
			key := fmt.Sprintf("ratelimit:ip:%s", ip)
			return rl.applyLimit(c, next, key, limit, window)
		}
	}
}

// LimitUser limits by user
func (rl *RateLimiter) LimitUser(limit int, window time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if rl.redis == nil {
				return next(c)
			}

			if c.Request().Method == http.MethodOptions {
				return next(c)
			}

			userID := c.Get("user_id")
			identifier := c.RealIP()
			if userID != nil {
				if uid, ok := userID.(string); ok && uid != "" {
					identifier = uid
				}
			}

			key := fmt.Sprintf("ratelimit:user:%s", identifier)
			return rl.applyLimit(c, next, key, limit, window)
		}
	}
}

// applyLimit sliding window logic
func (rl *RateLimiter) applyLimit(c echo.Context, next echo.HandlerFunc, key string, limit int, window time.Duration) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 3*time.Second)
	defer cancel()

	now := time.Now().UnixNano()
	windowStart := now - window.Nanoseconds()

	// Prune expired entries and inspect active request count before recording this request.
	checkPipe := rl.redis.Pipeline()
	checkPipe.ZRemRangeByScore(ctx, key, "-inf", fmt.Sprintf("%d", windowStart))
	countCmd := checkPipe.ZCard(ctx, key)

	if _, err := checkPipe.Exec(ctx); err != nil {
		if rl.logger != nil {
			rl.logger.Debug("ratelimit redis unavailable, failing open", slog.String("error", err.Error()))
		}
		return next(c)
	}

	count := int(countCmd.Val())
	resetTime := time.Now().Add(window).Unix()
	c.Response().Header().Set("X-RateLimit-Limit", strconv.Itoa(limit))
	c.Response().Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetTime, 10))

	if count >= limit {
		c.Response().Header().Set("X-RateLimit-Remaining", "0")
		return c.JSON(http.StatusTooManyRequests, apperror.ErrRateLimit)
	}

	// Record allowed request with a unique member ID so concurrent nanosecond calls never collide.
	nowMember := fmt.Sprintf("%d:%s", now, uuid.NewString())
	recordPipe := rl.redis.Pipeline()
	recordPipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: nowMember})
	recordPipe.Expire(ctx, key, window+time.Minute)
	_, _ = recordPipe.Exec(ctx)

	remaining := limit - (count + 1)
	if remaining < 0 {
		remaining = 0
	}
	c.Response().Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

	return next(c)
}
