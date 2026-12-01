package guardrails

import (
	"testing"
	"time"
)

func TestNormalizePhone(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"6281234567890@s.whatsapp.net", "6281234567890"},
		{"6281234567890:12@s.whatsapp.net", "6281234567890"},
		{"+62 812-3456-7890", "6281234567890"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := NormalizePhone(tc.in); got != tc.want {
			t.Fatalf("NormalizePhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestReadOnlyAndSelfMessage(t *testing.T) {
	g := New(Options{
		ReadOnly:       true,
		AllowedSenders: []string{"628123"},
	})
	if dec := g.CanReply(CheckInput{SenderJID: "628123@s.whatsapp.net", IsFromMe: true}); dec.Allowed || dec.Reason != "ignored_self_message" {
		t.Fatalf("expected ignored_self_message, got %+v", dec)
	}
	if dec := g.CanReply(CheckInput{SenderJID: "628123@s.whatsapp.net"}); dec.Allowed || dec.Reason != "read_only_mode" {
		t.Fatalf("expected read_only_mode, got %+v", dec)
	}
}

func TestWhitelistBlacklistGroupCooldownAndHourlyLimit(t *testing.T) {
	base := time.Unix(1000, 0)
	g := New(Options{
		ReadOnly:            false,
		AllowGroups:         false,
		AllowUnknownSenders: false,
		AllowedSenders:      []string{"628111"},
		BlockedSenders:      []string{"628777"},
		PerUserCooldown:     10 * time.Second,
		MaxRepliesPerHour:   2,
	})

	if dec := g.CanReply(CheckInput{SenderJID: "628999@s.whatsapp.net", Now: base}); dec.Allowed || dec.Reason != "sender_not_whitelisted" {
		t.Fatalf("expected sender_not_whitelisted, got %+v", dec)
	}

	if dec := g.CanReply(CheckInput{SenderJID: "120363000@g.us", IsGroup: true, Now: base}); dec.Allowed || dec.Reason != "group_blocked" {
		t.Fatalf("expected group_blocked, got %+v", dec)
	}

	// Even if AllowUnknownSenders were true, blacklist blocks sender.
	gUnknown := New(Options{
		ReadOnly:            false,
		AllowUnknownSenders: true,
		BlockedSenders:      []string{"628777"},
	})
	if dec := gUnknown.CanReply(CheckInput{SenderJID: "628777@s.whatsapp.net", Now: base}); dec.Allowed || dec.Reason != "sender_blacklisted" {
		t.Fatalf("expected sender_blacklisted, got %+v", dec)
	}

	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: base}); !dec.Allowed || dec.Reason != "ok" {
		t.Fatalf("expected allowed, got %+v", dec)
	}
	g.RecordReply("628111@s.whatsapp.net", base)

	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: base.Add(4 * time.Second)}); dec.Allowed || dec.Reason != "user_cooldown_active" {
		t.Fatalf("expected user_cooldown_active, got %+v", dec)
	}

	// Second reply after cooldown succeeds, third within hour hits rate limit.
	t2 := base.Add(15 * time.Second)
	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: t2}); !dec.Allowed {
		t.Fatalf("expected allowed after cooldown, got %+v", dec)
	}
	g.RecordReply("628111@s.whatsapp.net", t2)

	t3 := base.Add(30 * time.Second)
	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: t3}); dec.Allowed || dec.Reason != "hourly_rate_limit_reached" {
		t.Fatalf("expected hourly_rate_limit_reached, got %+v", dec)
	}
}

func TestCircuitBreakerAndDelayRange(t *testing.T) {
	now := time.Unix(2000, 0)
	g := New(Options{
		ReadOnly:             false,
		AllowUnknownSenders:  true,
		MaxConsecutiveErrors: 3,
		CircuitPause:         5 * time.Minute,
		MinReplyDelay:        2 * time.Second,
		MaxReplyDelay:        4500 * time.Millisecond,
	})

	if res := g.RecordError(now); res.CircuitTripped {
		t.Fatalf("should not trip on error 1")
	}
	if res := g.RecordError(now); res.CircuitTripped {
		t.Fatalf("should not trip on error 2")
	}
	if res := g.RecordError(now); !res.CircuitTripped {
		t.Fatalf("expected circuit trip on error 3")
	}

	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: now.Add(1 * time.Minute)}); dec.Allowed || dec.Reason != "circuit_breaker_open" {
		t.Fatalf("expected circuit_breaker_open, got %+v", dec)
	}

	if dec := g.CanReply(CheckInput{SenderJID: "628111@s.whatsapp.net", Now: now.Add(6 * time.Minute)}); !dec.Allowed {
		t.Fatalf("expected circuit closed after pause, got %+v", dec)
	}

	for i := 0; i < 20; i++ {
		d := g.NextDelay()
		if d < 2*time.Second || d > 4500*time.Millisecond {
			t.Fatalf("NextDelay() = %v out of range", d)
		}
	}
}
