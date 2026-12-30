package main

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"
)

const (
	loginWindow          = 15 * time.Minute
	maxFailuresPerClient = 5  // one user name from one address
	maxFailuresPerIP     = 20 // all user names from one address
	maxFailuresPerUser   = 50 // one user name from all addresses
)

type loginFailures struct {
	count   int
	resetAt time.Time
}

// loginLimiter slows down password guessing. The limits per address are low;
// the one per user name is high, so a stranger cannot easily lock the owner out.
type loginLimiter struct {
	mu       sync.Mutex
	failures map[string]loginFailures
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{failures: map[string]loginFailures{}}
}

func loginLimitKeys(username, ip string) map[string]int {
	return map[string]int{
		"client:" + username + "|" + ip: maxFailuresPerClient,
		"ip:" + ip:                      maxFailuresPerIP,
		"user:" + username:              maxFailuresPerUser,
	}
}

// begin counts the attempt before the password is checked, so parallel requests
// cannot pass the limit. It returns how long the client has to wait.
func (l *loginLimiter) begin(username, ip string, now time.Time) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.failures) > 1000 {
		for key, entry := range l.failures {
			if !now.Before(entry.resetAt) {
				delete(l.failures, key)
			}
		}
	}
	keys := loginLimitKeys(username, ip)
	wait := time.Duration(0)
	for key, limit := range keys {
		entry := l.failures[key]
		if now.Before(entry.resetAt) && entry.count >= limit {
			wait = max(wait, entry.resetAt.Sub(now))
		}
	}
	if wait > 0 {
		return wait
	}
	for key := range keys {
		entry := l.failures[key]
		if !now.Before(entry.resetAt) {
			entry = loginFailures{resetAt: now.Add(loginWindow)}
		}
		entry.count++
		l.failures[key] = entry
	}
	return 0
}

// succeed takes back the attempt counted by begin.
func (l *loginLimiter) succeed(username, ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key := range loginLimitKeys(username, ip) {
		entry := l.failures[key]
		entry.count--
		if entry.count <= 0 || strings.HasPrefix(key, "client:") {
			delete(l.failures, key)
			continue
		}
		l.failures[key] = entry
	}
}

// forget lifts the limits of a user who got a new password.
func (l *loginLimiter) forget(username string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for key := range l.failures {
		if key == "user:"+username || strings.HasPrefix(key, "client:"+username+"|") {
			delete(l.failures, key)
		}
	}
}

// clientIP trusts X-Real-IP only from the reverse proxy in the private network.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil || !(peer.Unmap().IsPrivate() || peer.Unmap().IsLoopback()) {
		return host
	}
	if forwarded, err := netip.ParseAddr(strings.TrimSpace(r.Header.Get("X-Real-IP"))); err == nil {
		return forwarded.Unmap().String()
	}
	return host
}
