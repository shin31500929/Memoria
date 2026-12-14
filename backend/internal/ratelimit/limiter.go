// Package ratelimit はキーごとの単純な固定ウィンドウ方式のレート制限を提供する。
//
// 状態はプロセスのメモリ内に保持するため、複数インスタンスで動かす場合は
// インスタンスごとの制限になる。
package ratelimit

import (
	"sync"
	"time"
)

type window struct {
	start time.Time
	count int
}

// Limiter はキーごとに一定時間内のリクエスト数を制限する。
type Limiter struct {
	mu      sync.Mutex
	limit   int
	period  time.Duration
	windows map[string]*window
	now     func() time.Time
	lastGC  time.Time
}

// New はperiodあたりlimit回までを許可するLimiterを生成する。
func New(limit int, period time.Duration) *Limiter {
	return &Limiter{
		limit:   limit,
		period:  period,
		windows: map[string]*window{},
		now:     time.Now,
	}
}

// Allow はkeyのリクエストを1回分記録し、制限内であればtrueを返す。
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.gc(now)

	w, ok := l.windows[key]
	if !ok || now.Sub(w.start) >= l.period {
		l.windows[key] = &window{start: now, count: 1}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

// gc は期限切れのウィンドウを定期的に削除し、メモリの増加を防ぐ。
func (l *Limiter) gc(now time.Time) {
	if now.Sub(l.lastGC) < l.period {
		return
	}
	for key, w := range l.windows {
		if now.Sub(w.start) >= l.period {
			delete(l.windows, key)
		}
	}
	l.lastGC = now
}
