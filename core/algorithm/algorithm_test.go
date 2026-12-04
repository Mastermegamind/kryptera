// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 MegaMind Technologies LTD.

package algorithm

import "testing"

func TestStateUsability(t *testing.T) {
	cases := []struct {
		s       State
		newOps  bool
		decrypt bool
	}{
		{StateExperimental, false, true},
		{StateUnderReview, false, true},
		{StateApproved, true, true},
		{StateRecommended, true, true},
		{StateRestricted, false, true},
		{StateDeprecated, false, true},
		{StateDisabled, false, false},
		{StateRevoked, false, false},
	}
	for _, c := range cases {
		if got := c.s.UsableForNewOps(); got != c.newOps {
			t.Errorf("%s.UsableForNewOps()=%v want %v", c.s, got, c.newOps)
		}
		if got := c.s.UsableForDecrypt(); got != c.decrypt {
			t.Errorf("%s.UsableForDecrypt()=%v want %v", c.s, got, c.decrypt)
		}
		if c.s.String() == "" {
			t.Errorf("state %d has empty String()", uint8(c.s))
		}
	}
}

func TestDefaultRegistry(t *testing.T) {
	r := Default()
	s, ok := r.Lookup(SuiteAES256GCM)
	if !ok {
		t.Fatal("AES-256-GCM not registered in default registry")
	}
	if s.KeySize != 32 || s.NonceSize != 12 || s.TagSize != 16 {
		t.Errorf("AES-256-GCM params = %+v", s)
	}
	if !s.State.UsableForNewOps() {
		t.Errorf("AES-256-GCM should be usable for new ops, state=%s", s.State)
	}
	x, ok := r.Lookup(SuiteXChaCha20Poly1305)
	if !ok {
		t.Fatal("XChaCha20-Poly1305 not registered")
	}
	if x.State != StateUnderReview {
		t.Errorf("XChaCha20 state = %s, want under-review", x.State)
	}
	if _, ok := r.Lookup(SuiteUnknown); ok {
		t.Error("SuiteUnknown should not be registered")
	}
}
