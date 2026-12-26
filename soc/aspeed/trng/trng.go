// ASPEED True Random Number Generator (TRNG) driver
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package trng implements a driver for the ASPEED random number generator with
// a data valid flag, adopting the following reference specifications:
//   - AST2600 A3 Datasheet v1.6, SCU530 and SCU534
//   - AST2750 A2 Datasheet v1.11, SCUIO0F0 and SCUIO0F4
//
// The generator is a noise source of unknown quality, its samples must be
// checked and conditioned before use.
//
// This package is only meant to be used with `GOOS=tamago` as supported by the
// TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package trng

import (
	"github.com/usbarmory/tamago/internal/reg"
)

// TRNG registers
const (
	TRNG_CTRL = 0x00
	// data valid, cleared by reading TRNG_DATA
	CTRL_VALID = 31
	// noise source selection, the valid flag requires bit 4 on the AST2600
	CTRL_SOURCE = 4
	// disables the generator
	CTRL_DISABLE = 0

	TRNG_DATA = 0x04
)

// sourceSelect is the noise source used by the Linux driver of ASPEED.
const sourceSelect = 0b11

// maxPolls bounds the wait for a sample. The generator needs 1 us for each,
// the wait is long enough on any bus clock and does not depend on a timer, as
// the runtime takes samples before timers are initialized.
const maxPolls = 10000

// TRNG represents a random number generator instance.
type TRNG struct {
	// Base register
	Base uint32
}

// Init enables the generator, registers must be writable.
func (hw *TRNG) Init() {
	ctrl := reg.Read(hw.Base + TRNG_CTRL)
	ctrl &^= 1 << CTRL_DISABLE
	ctrl |= sourceSelect << CTRL_SOURCE
	reg.Write(hw.Base+TRNG_CTRL, ctrl)
}

// Sample returns an unchecked sample of the generator. It returns 0 when the
// generator does not answer, which repeated fails the health tests.
func (hw *TRNG) Sample() uint32 {
	for range maxPolls {
		if reg.Read(hw.Base+TRNG_CTRL)>>CTRL_VALID == 1 {
			return reg.Read(hw.Base + TRNG_DATA)
		}
	}

	return 0
}
