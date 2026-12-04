// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package keylifecycle

import (
	"errors"
	"testing"
	"time"
)

var testID = [16]byte{0xDE, 0xAD, 0xBE, 0xEF}

// fixedClock returns a clock that advances 1s per call, so event timestamps are
// deterministic and strictly increasing.
func fixedClock() func() time.Time {
	base := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	n := 0
	return func() time.Time {
		t := base.Add(time.Duration(n) * time.Second)
		n++
		return t
	}
}

func newKey(t *testing.T) *Key {
	t.Helper()
	k, err := New(testID, 1, "ops@megamind", "initial generation", WithClock(fixedClock()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return k
}

func TestStateCapabilities(t *testing.T) {
	cases := []struct {
		s       State
		newOps  bool
		decrypt bool
		term    bool
	}{
		{StateUnspecified, false, false, false},
		{Pending, false, false, false},
		{Active, true, true, false},
		{Deprecated, false, true, false},
		{Suspended, false, false, false},
		{Expired, false, true, false},
		{Revoked, false, false, true},
		{Destroyed, false, false, true},
	}
	for _, c := range cases {
		if got := c.s.UsableForNewOps(); got != c.newOps {
			t.Errorf("%s.UsableForNewOps()=%v want %v", c.s, got, c.newOps)
		}
		if got := c.s.UsableForDecrypt(); got != c.decrypt {
			t.Errorf("%s.UsableForDecrypt()=%v want %v", c.s, got, c.decrypt)
		}
		if got := c.s.IsTerminalForUse(); got != c.term {
			t.Errorf("%s.IsTerminalForUse()=%v want %v", c.s, got, c.term)
		}
		if c.s.String() == "" {
			t.Errorf("state %d has empty String()", uint8(c.s))
		}
	}
}

func TestNewStartsPending(t *testing.T) {
	k := newKey(t)
	if k.State() != Pending {
		t.Errorf("state = %s, want pending", k.State())
	}
	if k.ID() != testID || k.Version() != 1 {
		t.Errorf("id/version wrong: %x v%d", k.ID(), k.Version())
	}
	ev := k.Events()
	if len(ev) != 1 || ev[0].Operation != "generate" || ev[0].To != Pending {
		t.Fatalf("expected one generate event to pending, got %+v", ev)
	}
	if ev[0].Actor != "ops@megamind" || ev[0].Reason != "initial generation" {
		t.Errorf("generate event missing actor/reason: %+v", ev[0])
	}
}

func TestNewRequiresAuditFields(t *testing.T) {
	if _, err := New(testID, 1, "", "reason"); !errors.Is(err, ErrMissingActor) {
		t.Errorf("empty actor: got %v, want ErrMissingActor", err)
	}
	if _, err := New(testID, 1, "actor", ""); !errors.Is(err, ErrMissingReason) {
		t.Errorf("empty reason: got %v, want ErrMissingReason", err)
	}
}

func TestHappyPathActivateDeprecateDestroy(t *testing.T) {
	k := newKey(t)
	must(t, k.Activate("a", "put into service"))
	if !k.UsableForNewOps() || !k.UsableForDecrypt() {
		t.Error("active key should be usable for new ops and decrypt")
	}
	must(t, k.Deprecate("a", "rotated to v2"))
	if k.UsableForNewOps() {
		t.Error("deprecated key must not be usable for new ops")
	}
	if !k.UsableForDecrypt() {
		t.Error("deprecated key must still decrypt (migration)")
	}
	must(t, k.Destroy("a", "migration complete, verified decryptable"))
	if k.State() != Destroyed || k.UsableForDecrypt() {
		t.Errorf("destroyed key still usable or wrong state: %s", k.State())
	}
	// generate, activate, deprecate, destroy = 4 events, timestamps increasing.
	ev := k.Events()
	if len(ev) != 4 {
		t.Fatalf("expected 4 events, got %d", len(ev))
	}
	for i := 1; i < len(ev); i++ {
		if !ev[i].Time.After(ev[i-1].Time) {
			t.Errorf("event %d time not after previous", i)
		}
		if ev[i].From != ev[i-1].To {
			t.Errorf("event %d From %s != previous To %s", i, ev[i].From, ev[i-1].To)
		}
	}
}

func TestSuspendResumeReturnsToPriorState(t *testing.T) {
	// From Active.
	k := newKey(t)
	must(t, k.Activate("a", "svc"))
	must(t, k.Suspend("a", "incident hold"))
	if k.State() != Suspended || k.UsableForDecrypt() {
		t.Error("suspended key must not be usable")
	}
	must(t, k.Resume("a", "incident cleared"))
	if k.State() != Active {
		t.Errorf("resume from active-suspend -> %s, want active", k.State())
	}

	// From Deprecated.
	k2 := newKey(t)
	must(t, k2.Activate("a", "svc"))
	must(t, k2.Deprecate("a", "rotated"))
	must(t, k2.Suspend("a", "hold"))
	must(t, k2.Resume("a", "cleared"))
	if k2.State() != Deprecated {
		t.Errorf("resume from deprecated-suspend -> %s, want deprecated", k2.State())
	}
}

func TestInvalidTransitions(t *testing.T) {
	// Deprecate before Activate.
	k := newKey(t)
	if err := k.Deprecate("a", "x"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("deprecate from pending: got %v, want ErrInvalidTransition", err)
	}
	if k.State() != Pending {
		t.Errorf("failed transition changed state to %s", k.State())
	}
	if len(k.Events()) != 1 {
		t.Errorf("failed transition recorded an event: %d events", len(k.Events()))
	}

	// Activate twice.
	must(t, k.Activate("a", "svc"))
	if err := k.Activate("a", "again"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("double activate: got %v, want ErrInvalidTransition", err)
	}

	// Destroy an Active key directly is not allowed.
	if err := k.Destroy("a", "x"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("destroy from active: got %v, want ErrInvalidTransition", err)
	}

	// Resume a non-suspended key.
	if err := k.Resume("a", "x"); !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("resume from active: got %v, want ErrInvalidTransition", err)
	}
}

func TestRevokeIsTerminalForUseButDestroyable(t *testing.T) {
	k := newKey(t)
	must(t, k.Activate("a", "svc"))
	must(t, k.Revoke("secops", "key compromise suspected"))
	if k.State() != Revoked || k.UsableForNewOps() || k.UsableForDecrypt() {
		t.Error("revoked key must be fully unusable")
	}
	// Revoked -> Destroyed is allowed.
	must(t, k.Destroy("secops", "post-incident destruction"))
	if k.State() != Destroyed {
		t.Errorf("state = %s, want destroyed", k.State())
	}
}

func TestDestroyedIsFullyTerminal(t *testing.T) {
	k := newKey(t)
	must(t, k.Activate("a", "svc"))
	must(t, k.Revoke("a", "compromise"))
	must(t, k.Destroy("a", "cleanup"))
	// No transition out of Destroyed.
	for name, fn := range map[string]func(string, string) error{
		"activate": k.Activate, "deprecate": k.Deprecate, "suspend": k.Suspend,
		"resume": k.Resume, "expire": k.Expire, "revoke": k.Revoke, "destroy": k.Destroy,
	} {
		if err := fn("a", "x"); !errors.Is(err, ErrInvalidTransition) {
			t.Errorf("%s from destroyed: got %v, want ErrInvalidTransition", name, err)
		}
	}
}

func TestRevokeFromManyStates(t *testing.T) {
	// Pending, Active, Deprecated, Suspended, Expired can all be revoked.
	mk := func(to State) *Key {
		k := newKey(t)
		switch to {
		case Pending:
		case Active:
			must(t, k.Activate("a", "svc"))
		case Deprecated:
			must(t, k.Activate("a", "svc"))
			must(t, k.Deprecate("a", "rot"))
		case Suspended:
			must(t, k.Activate("a", "svc"))
			must(t, k.Suspend("a", "hold"))
		case Expired:
			must(t, k.Activate("a", "svc"))
			must(t, k.Expire("a", "ttl"))
		}
		return k
	}
	for _, s := range []State{Pending, Active, Deprecated, Suspended, Expired} {
		k := mk(s)
		if err := k.Revoke("a", "compromise"); err != nil {
			t.Errorf("revoke from %s: %v", s, err)
		}
	}
}

func TestTransitionRequiresAuditFields(t *testing.T) {
	k := newKey(t)
	if err := k.Activate("", "reason"); !errors.Is(err, ErrMissingActor) {
		t.Errorf("activate no actor: got %v, want ErrMissingActor", err)
	}
	if err := k.Activate("actor", ""); !errors.Is(err, ErrMissingReason) {
		t.Errorf("activate no reason: got %v, want ErrMissingReason", err)
	}
	if k.State() != Pending {
		t.Errorf("failed audited transition changed state to %s", k.State())
	}
}

func TestEventsReturnsCopy(t *testing.T) {
	k := newKey(t)
	ev := k.Events()
	ev[0].Actor = "tampered"
	if k.Events()[0].Actor == "tampered" {
		t.Error("Events() exposed internal slice; mutation leaked back")
	}
}

func TestExpiry(t *testing.T) {
	exp := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	k, err := New(testID, 1, "a", "gen", WithClock(fixedClock()), WithExpiry(exp))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, ok := k.ExpiresAt()
	if !ok || !got.Equal(exp) {
		t.Errorf("ExpiresAt = %v,%v want %v,true", got, ok, exp)
	}
	if k.Due(exp.Add(-time.Second)) {
		t.Error("not due before expiry")
	}
	if !k.Due(exp) || !k.Due(exp.Add(time.Second)) {
		t.Error("should be due at/after expiry")
	}
	// No expiry set.
	k2 := newKey(t)
	if _, ok := k2.ExpiresAt(); ok {
		t.Error("key without expiry reports one")
	}
	if k2.Due(time.Now()) {
		t.Error("key without expiry is never due")
	}
}

func TestZeroValueStateIsInert(t *testing.T) {
	var s State // StateUnspecified
	if s.UsableForNewOps() || s.UsableForDecrypt() {
		t.Error("zero-value state must grant no capability (fail-closed)")
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
