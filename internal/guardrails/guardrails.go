// Package guardrails implements thread-safe anti-spam and safety controls
// for automated WhatsApp replies: read-only mode, sender whitelist/blacklist,
// group blocking, per-user cooldowns, hourly rate limits, human-like delays,
// and an automatic circuit breaker.
package guardrails

import (
	"math/rand"
	"strings"
	"sync"
	"time"
)

// Options configures guardrail enforcement policies.
type Options struct {
	ReadOnly             bool
	AllowGroups          bool
	AllowUnknownSenders  bool
	AllowedSenders       []string
	BlockedSenders       []string
	PerUserCooldown      time.Duration
	MaxRepliesPerHour    int
	MinReplyDelay        time.Duration
	MaxReplyDelay        time.Duration
	MaxConsecutiveErrors int
	CircuitPause         time.Duration
}

// CheckInput represents an incoming message evaluated against guardrails.
type CheckInput struct {
	SenderJID string
	IsGroup   bool
	IsFromMe  bool
	Now       time.Time
}

// Decision describes whether a reply is permitted and the reason code.
type Decision struct {
	Allowed bool
	Reason  string
}

// ErrorOutcome reports whether consecutive errors tripped the circuit breaker.
type ErrorOutcome struct {
	CircuitTripped    bool
	OpenUntil         time.Time
	ConsecutiveErrors int
}

// Guardrails enforces safety and rate-limit rules across concurrent message handlers.
type Guardrails struct {
	mu                   sync.Mutex
	readOnly             bool
	allowGroups          bool
	allowUnknownSenders  bool
	allowedSenders       map[string]struct{}
	blockedSenders       map[string]struct{}
	perUserCooldown      time.Duration
	maxRepliesPerHour    int
	minReplyDelay        time.Duration
	maxReplyDelay        time.Duration
	maxConsecutiveErrors int
	circuitPause         time.Duration

	userLastReplyAt   map[string]time.Time
	hourlyTimestamps  []time.Time
	consecutiveErrors int
	circuitOpenUntil  time.Time
	rng               *rand.Rand
}

// NormalizePhone extracts numeric phone digits from a WhatsApp JID or phone string.
func NormalizePhone(jidOrPhone string) string {
	trimmed := strings.TrimSpace(jidOrPhone)
	if trimmed == "" {
		return ""
	}
	base := strings.SplitN(trimmed, "@", 2)[0]
	base = strings.SplitN(base, ":", 2)[0]

	var b strings.Builder
	b.Grow(len(base))
	for i := 0; i < len(base); i++ {
		c := base[i]
		if c >= '0' && c <= '9' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func toPhoneSet(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		if phone := NormalizePhone(item); phone != "" {
			set[phone] = struct{}{}
		}
	}
	return set
}

// New constructs a Guardrails instance with safe defaults for unset fields.
func New(opts Options) *Guardrails {
	if opts.PerUserCooldown <= 0 {
		opts.PerUserCooldown = 15 * time.Second
	}
	if opts.MaxRepliesPerHour <= 0 {
		opts.MaxRepliesPerHour = 30
	}
	if opts.MinReplyDelay <= 0 {
		opts.MinReplyDelay = 2 * time.Second
	}
	if opts.MaxReplyDelay <= 0 {
		opts.MaxReplyDelay = 4500 * time.Millisecond
	}
	if opts.MaxConsecutiveErrors <= 0 {
		opts.MaxConsecutiveErrors = 3
	}
	if opts.CircuitPause <= 0 {
		opts.CircuitPause = 10 * time.Minute
	}

	return &Guardrails{
		readOnly:             opts.ReadOnly,
		allowGroups:          opts.AllowGroups,
		allowUnknownSenders:  opts.AllowUnknownSenders,
		allowedSenders:       toPhoneSet(opts.AllowedSenders),
		blockedSenders:       toPhoneSet(opts.BlockedSenders),
		perUserCooldown:      opts.PerUserCooldown,
		maxRepliesPerHour:    opts.MaxRepliesPerHour,
		minReplyDelay:        opts.MinReplyDelay,
		maxReplyDelay:        opts.MaxReplyDelay,
		maxConsecutiveErrors: opts.MaxConsecutiveErrors,
		circuitPause:         opts.CircuitPause,
		userLastReplyAt:      make(map[string]time.Time),
		rng:                  rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// ReadOnly returns true if outbound replies are disabled.
func (g *Guardrails) ReadOnly() bool { return g.readOnly }

// AllowGroups returns true if group messages may be answered.
func (g *Guardrails) AllowGroups() bool { return g.allowGroups }

// AllowUnknownSenders returns true if non-whitelisted private chats are allowed.
func (g *Guardrails) AllowUnknownSenders() bool { return g.allowUnknownSenders }

// AllowedSendersCount returns the number of whitelisted phone numbers.
func (g *Guardrails) AllowedSendersCount() int { return len(g.allowedSenders) }

// MaxRepliesPerHour returns the configured hourly reply cap.
func (g *Guardrails) MaxRepliesPerHour() int { return g.maxRepliesPerHour }

func (g *Guardrails) pruneOldHourly(now time.Time) {
	cutoff := now.Add(-1 * time.Hour)
	idx := 0
	for idx < len(g.hourlyTimestamps) && g.hourlyTimestamps[idx].Before(cutoff) {
		idx++
	}
	if idx > 0 {
		g.hourlyTimestamps = append([]time.Time(nil), g.hourlyTimestamps[idx:]...)
	}
}

// CanReply evaluates whether an outbound reply to the given sender is permitted.
func (g *Guardrails) CanReply(in CheckInput) Decision {
	if in.IsFromMe {
		return Decision{Allowed: false, Reason: "ignored_self_message"}
	}
	if g.readOnly {
		return Decision{Allowed: false, Reason: "read_only_mode"}
	}

	now := in.Now
	if now.IsZero() {
		now = time.Now()
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.circuitOpenUntil.IsZero() && now.Before(g.circuitOpenUntil) {
		return Decision{Allowed: false, Reason: "circuit_breaker_open"}
	}
	if in.IsGroup && !g.allowGroups {
		return Decision{Allowed: false, Reason: "group_blocked"}
	}

	phone := NormalizePhone(in.SenderJID)
	if phone == "" {
		return Decision{Allowed: false, Reason: "invalid_sender"}
	}
	if _, blocked := g.blockedSenders[phone]; blocked {
		return Decision{Allowed: false, Reason: "sender_blacklisted"}
	}
	if _, ok := g.allowedSenders[phone]; !ok && !g.allowUnknownSenders {
		return Decision{Allowed: false, Reason: "sender_not_whitelisted"}
	}

	if last, ok := g.userLastReplyAt[phone]; ok && now.Sub(last) < g.perUserCooldown {
		return Decision{Allowed: false, Reason: "user_cooldown_active"}
	}

	g.pruneOldHourly(now)
	if len(g.hourlyTimestamps) >= g.maxRepliesPerHour {
		return Decision{Allowed: false, Reason: "hourly_rate_limit_reached"}
	}

	return Decision{Allowed: true, Reason: "ok"}
}

// RecordReply records a successful outbound reply and resets consecutive error counters.
func (g *Guardrails) RecordReply(senderJID string, now time.Time) {
	if now.IsZero() {
		now = time.Now()
	}
	phone := NormalizePhone(senderJID)

	g.mu.Lock()
	defer g.mu.Unlock()

	if phone != "" {
		g.userLastReplyAt[phone] = now
	}
	g.hourlyTimestamps = append(g.hourlyTimestamps, now)
	g.consecutiveErrors = 0
}

// RecordError increments consecutive send errors and opens the circuit breaker at threshold.
func (g *Guardrails) RecordError(now time.Time) ErrorOutcome {
	if now.IsZero() {
		now = time.Now()
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	g.consecutiveErrors++
	if g.consecutiveErrors >= g.maxConsecutiveErrors {
		g.circuitOpenUntil = now.Add(g.circuitPause)
		return ErrorOutcome{
			CircuitTripped:    true,
			OpenUntil:         g.circuitOpenUntil,
			ConsecutiveErrors: g.consecutiveErrors,
		}
	}
	return ErrorOutcome{
		CircuitTripped:    false,
		ConsecutiveErrors: g.consecutiveErrors,
	}
}

// RecordSuccess resets the consecutive error counter.
func (g *Guardrails) RecordSuccess() {
	g.mu.Lock()
	g.consecutiveErrors = 0
	g.mu.Unlock()
}

// NextDelay returns a randomized human-like typing delay within the configured bounds.
func (g *Guardrails) NextDelay() time.Duration {
	minD := g.minReplyDelay
	maxD := g.maxReplyDelay
	if minD > maxD {
		minD, maxD = maxD, minD
	}
	span := maxD - minD
	if span <= 0 {
		return minD
	}
	g.mu.Lock()
	offset := time.Duration(g.rng.Int63n(int64(span) + 1))
	g.mu.Unlock()
	return minD + offset
}
