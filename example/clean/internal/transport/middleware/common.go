package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"sync"
	"time"
)

type limiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
}

func newLimiter(rate float64, burst int) *limiter {
	if rate <= 0 || burst <= 0 {
		return nil
	}
	return &limiter{
		rate:   rate,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   time.Now(),
	}
}

func (l *limiter) allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(l.last).Seconds()
	l.last = now
	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	if l.tokens < 1 {
		return false
	}
	l.tokens -= 1
	return true
}

type keyedLimiter struct {
	mu       sync.Mutex
	rate     float64
	burst    int
	entries  map[string]*limiter
	lastSeen map[string]time.Time
}

func newKeyedLimiter(rate float64, burst int) *keyedLimiter {
	if rate <= 0 || burst <= 0 {
		return nil
	}
	return &keyedLimiter{
		rate:     rate,
		burst:    burst,
		entries:  make(map[string]*limiter),
		lastSeen: make(map[string]time.Time),
	}
}

func (k *keyedLimiter) allow(key string) bool {
	if key == "" {
		key = "global"
	}
	now := time.Now()
	k.mu.Lock()
	lim := k.entries[key]
	if lim == nil {
		lim = newLimiter(k.rate, k.burst)
		k.entries[key] = lim
	}
	k.lastSeen[key] = now
	// Cleanup occasionally
	for kKey, seen := range k.lastSeen {
		if now.Sub(seen) > 10*time.Minute {
			delete(k.lastSeen, kKey)
			delete(k.entries, kKey)
		}
	}
	k.mu.Unlock()
	return lim.allow()
}

func validateJWT(token string, secret string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	var header map[string]any
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return false
	}
	if alg, ok := header["alg"].(string); ok && alg != "HS256" {
		return false
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	expected := mac.Sum(nil)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	if !hmac.Equal(sig, expected) {
		return false
	}
	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return false
	}
	if expRaw, ok := payload["exp"]; ok {
		switch value := expRaw.(type) {
		case float64:
			if time.Unix(int64(value), 0).Before(time.Now()) {
				return false
			}
		case json.Number:
			if exp, err := value.Int64(); err == nil {
				if time.Unix(exp, 0).Before(time.Now()) {
					return false
				}
			}
		}
	}
	return true
}
