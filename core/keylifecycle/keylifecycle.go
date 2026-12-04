// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

// Package keylifecycle implements the key lifecycle state machine from docs/03
// §4. It is distinct from the algorithm/suite lifecycle in package algorithm
// (which governs whether a cryptographic suite may be used); this governs the
// state of an individual key version.
//
// States and the capabilities each grants (docs/03 §4.1):
//
//	State       NewOps  Decrypt/Verify/Unwrap
//	Pending      no      no
//	Active       YES     yes
//	Deprecated   no      yes   (migration after rotation)
//	Suspended    no      no    (until resumed)
//	Expired      no      yes   (policy-dependent; default allow so data is not orphaned)
//	Revoked      no      NO    (hard stop; terminal for use)
//	Destroyed    no      no    (terminal)
//
// [NORMATIVE, docs/03 §4.1] Every transition is audited with actor, time, reason,
// and key id/version. This package enforces that: a transition with no actor or
// no reason is refused, and each successful transition appends an immutable Event.
// Revoked and Destroyed are terminal for use.
//
// The state is encapsulated: it can only change through the transition methods,
// so no state change can bypass the audit log. The zero value of State is
// StateUnspecified, which grants no capability (fail-closed).
//
// Scope: this is the transition mechanism only. Persistence, access control /
// separation-of-duties / M-of-N approval for high-impact operations, custody, and
// rotation orchestration (docs/03 §5–§8) are separate control-plane concerns and
// are NOT implemented here. Status: experimental, pre-independent-review.
package keylifecycle

import (
	"errors"
	"fmt"
	"time"
)

// State is a key version's lifecycle state.
type State uint8

const (
	// StateUnspecified is the zero value and grants no capability (fail-closed).
	StateUnspecified State = iota
	// Pending: generated, not yet usable.
	Pending
	// Active: the current primary version; usable for all operations.
	Active
	// Deprecated is set when a key is superseded by a newer version
	// (post-rotation); it remains usable for decrypt/verify/unwrap only.
	Deprecated
	// Suspended: temporarily disabled (incident/hold); no use until resumed.
	Suspended
	// Expired: past its expiry; no new operations (decrypt policy-dependent).
	Expired
	// Revoked: compromised/withdrawn; hard stop, terminal for use.
	Revoked
	// Destroyed: key material irrecoverably removed; terminal.
	Destroyed
)

func (s State) String() string {
	switch s {
	case StateUnspecified:
		return "unspecified"
	case Pending:
		return "pending"
	case Active:
		return "active"
	case Deprecated:
		return "deprecated"
	case Suspended:
		return "suspended"
	case Expired:
		return "expired"
	case Revoked:
		return "revoked"
	case Destroyed:
		return "destroyed"
	default:
		return fmt.Sprintf("State(%d)", uint8(s))
	}
}

// UsableForNewOps reports whether new encrypt/sign/wrap operations may use a key
// in this state. Only Active keys may be used for new operations.
func (s State) UsableForNewOps() bool { return s == Active }

// UsableForDecrypt reports whether decrypt/verify/unwrap may use a key in this
// state. Active, Deprecated (migration) and Expired (policy default) are allowed;
// Pending, Suspended, Revoked and Destroyed are not.
func (s State) UsableForDecrypt() bool {
	switch s {
	case Active, Deprecated, Expired:
		return true
	default:
		return false
	}
}

// IsTerminalForUse reports whether the key can never be used again. Revoked and
// Destroyed are terminal for use.
func (s State) IsTerminalForUse() bool { return s == Revoked || s == Destroyed }

// Event is an immutable audit record of one lifecycle transition (docs/03 §4.1).
type Event struct {
	KeyID      [16]byte
	KeyVersion uint32
	Operation  string
	From       State
	To         State
	Actor      string
	Reason     string
	Time       time.Time
}

// Errors returned by this package.
var (
	ErrMissingActor      = errors.New("kryptera/keylifecycle: transition requires an actor (audit)")
	ErrMissingReason     = errors.New("kryptera/keylifecycle: transition requires a reason (audit)")
	ErrInvalidTransition = errors.New("kryptera/keylifecycle: invalid state transition")
)

// Key is a single key version's lifecycle record. All state is encapsulated;
// mutate it only through the transition methods, each of which audits. Not safe
// for concurrent use; the caller serializes access (e.g. per-row in storage).
type Key struct {
	id       [16]byte
	version  uint32
	state    State
	resumeTo State // the state Resume returns to after Suspended
	created  time.Time
	expires  time.Time // zero means no expiry
	events   []Event
	now      func() time.Time
}

// Option configures a new Key.
type Option func(*Key)

// WithClock injects a time source (for deterministic tests). Default time.Now.
func WithClock(now func() time.Time) Option {
	return func(k *Key) {
		if now != nil {
			k.now = now
		}
	}
}

// WithExpiry sets an expiry timestamp recorded on the key. A zero time means no
// expiry. Expiry is metadata; the Expire transition is still explicit and audited.
func WithExpiry(t time.Time) Option {
	return func(k *Key) { k.expires = t }
}

// New creates a key version in the Pending state and records the generating
// event. actor and reason are required (audit).
func New(id [16]byte, version uint32, actor, reason string, opts ...Option) (*Key, error) {
	if actor == "" {
		return nil, ErrMissingActor
	}
	if reason == "" {
		return nil, ErrMissingReason
	}
	k := &Key{id: id, version: version, state: StateUnspecified, now: time.Now}
	for _, o := range opts {
		o(k)
	}
	k.created = k.now()
	k.record("generate", StateUnspecified, Pending, actor, reason)
	k.state = Pending
	return k, nil
}

// Accessors (read-only).

func (k *Key) ID() [16]byte         { return k.id }
func (k *Key) Version() uint32      { return k.version }
func (k *Key) State() State         { return k.state }
func (k *Key) CreatedAt() time.Time { return k.created }

// ExpiresAt returns the expiry and whether one is set.
func (k *Key) ExpiresAt() (time.Time, bool) { return k.expires, !k.expires.IsZero() }

// Due reports whether the key has an expiry that is at or before now. It does not
// change state; call Expire to transition (so the change is audited).
func (k *Key) Due(now time.Time) bool {
	return !k.expires.IsZero() && !now.Before(k.expires)
}

// Events returns a copy of the audit log, oldest first.
func (k *Key) Events() []Event {
	out := make([]Event, len(k.events))
	copy(out, k.events)
	return out
}

// UsableForNewOps / UsableForDecrypt delegate to the current state.
func (k *Key) UsableForNewOps() bool  { return k.state.UsableForNewOps() }
func (k *Key) UsableForDecrypt() bool { return k.state.UsableForDecrypt() }

func (k *Key) record(op string, from, to State, actor, reason string) {
	k.events = append(k.events, Event{
		KeyID: k.id, KeyVersion: k.version,
		Operation: op, From: from, To: to,
		Actor: actor, Reason: reason, Time: k.now(),
	})
}

// contains reports whether s is in set.
func contains(set []State, s State) bool {
	for _, x := range set {
		if x == s {
			return true
		}
	}
	return false
}

// transition validates and applies a single transition, auditing on success.
func (k *Key) transition(op string, to State, actor, reason string, allowedFrom ...State) error {
	if actor == "" {
		return ErrMissingActor
	}
	if reason == "" {
		return ErrMissingReason
	}
	if !contains(allowedFrom, k.state) {
		return fmt.Errorf("%w: cannot %s from %s", ErrInvalidTransition, op, k.state)
	}
	from := k.state
	k.state = to
	k.record(op, from, to, actor, reason)
	return nil
}

// Activate: Pending -> Active.
func (k *Key) Activate(actor, reason string) error {
	return k.transition("activate", Active, actor, reason, Pending)
}

// Deprecate: Active -> Deprecated (e.g. after rotation supersedes this version).
func (k *Key) Deprecate(actor, reason string) error {
	return k.transition("deprecate", Deprecated, actor, reason, Active)
}

// Suspend: Active or Deprecated -> Suspended. Resume returns to the prior state.
func (k *Key) Suspend(actor, reason string) error {
	from := k.state
	if err := k.transition("suspend", Suspended, actor, reason, Active, Deprecated); err != nil {
		return err
	}
	k.resumeTo = from
	return nil
}

// Resume: Suspended -> the state it was suspended from (Active or Deprecated).
func (k *Key) Resume(actor, reason string) error {
	to := k.resumeTo
	if to != Active && to != Deprecated {
		to = Active
	}
	return k.transition("resume", to, actor, reason, Suspended)
}

// Expire: Active or Deprecated -> Expired.
func (k *Key) Expire(actor, reason string) error {
	return k.transition("expire", Expired, actor, reason, Active, Deprecated)
}

// Revoke: any non-terminal state -> Revoked (hard stop). Terminal for use.
func (k *Key) Revoke(actor, reason string) error {
	return k.transition("revoke", Revoked, actor, reason,
		Pending, Active, Deprecated, Suspended, Expired)
}

// Destroy: Pending, Deprecated, Suspended, Expired or Revoked -> Destroyed.
// Active keys must be deprecated or revoked first; Destroyed is terminal.
//
// [NORMATIVE, docs/03 §5] The caller MUST verify that dependent objects remain
// decryptable (or are re-encrypted) before destroying a key that protected data;
// this package does not and cannot check that.
func (k *Key) Destroy(actor, reason string) error {
	return k.transition("destroy", Destroyed, actor, reason,
		Pending, Deprecated, Suspended, Expired, Revoked)
}
