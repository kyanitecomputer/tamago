// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package rng

import (
	"errors"
	"math/bits"
)

// ErrHealth is the failure of a health test of a noise source.
var ErrHealth = errors.New("noise source health test failed")

// Health tests parameters, for samples assumed to hold at least 2 bits of
// min-entropy and a false positive probability of 2^-20 (NIST SP 800-90B,
// 4.4.1 and 4.4.2).
const (
	// consecutive identical samples (repetition count test)
	rctCutoff = 11
	// samples of an adaptive proportion test window
	aptWindow = 512
	// identical samples in a window, of the first sample of the window
	aptCutoff = 177
	// samples of the startup test (SP 800-90B, 4.3)
	startupSamples = 1024
)

// Health runs the continuous health tests of a noise source of 32-bit
// samples: the repetition count test and the adaptive proportion test.
type Health struct {
	started bool

	last uint32
	run  int

	first uint32
	seen  int
	same  int
}

// Check updates the tests with a sample, it returns ErrHealth when a test
// fails.
func (h *Health) Check(sample uint32) error {
	if !h.started {
		h.started = true
		h.last, h.run = sample, 1
		h.first, h.seen, h.same = sample, 1, 1
		return nil
	}

	if sample == h.last {
		h.run++
	} else {
		h.last, h.run = sample, 1
	}

	if h.seen == aptWindow {
		h.first, h.seen, h.same = sample, 0, 0
	}

	h.seen++

	if sample == h.first {
		h.same++
	}

	if h.run >= rctCutoff || h.same >= aptCutoff {
		return ErrHealth
	}

	return nil
}

// Startup runs the health tests on the first samples of a noise source, with
// the additional condition that every bit of the samples changes value.
func (h *Health) Startup(sample func() uint32) error {
	var set, clear uint32 = 0, 0xffffffff

	for range startupSamples {
		s := sample()

		if err := h.Check(s); err != nil {
			return err
		}

		set |= s
		clear &= s
	}

	if bits.OnesCount32(set&^clear) != 32 {
		return ErrHealth
	}

	return nil
}
