// ASPEED watchdog timer driver for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package wdt implements a driver for the ASPEED watchdog timers present on
// AST2400, AST2500, AST2600 and AST2700 SoCs, adopting the following reference
// specifications:
//   - AST2500/AST2520 A2 Datasheet v1.8 (Jul 2020), chapter 41
//   - AST2600 A3 Datasheet v1.6 (Jul 2024), chapter 46
//   - AST2750 A2 Datasheet v1.11 (Mar 2026), chapter 62
//
// Each of the 32-bit down counters runs at 1 MHz and resets the SoC when it is
// not restarted before it reaches zero.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` and
// `GOOS=tamago GOARCH=arm64` as supported by the TamaGo framework for bare
// metal Go, see https://github.com/usbarmory/tamago.
package wdt

import (
	"math"
	"time"

	"github.com/usbarmory/tamago/internal/reg"
)

// WDT registers
const (
	WDT_COUNTER = 0x00
	WDT_RELOAD  = 0x04

	WDT_RESTART = 0x08
	// restartKey reloads the counter, when written to WDT_RESTART.
	restartKey = 0x4755

	WDT_STATUS = 0x10
	// STATUS_TIMEOUT is set when the counter reached zero.
	STATUS_TIMEOUT = 0

	WDT_CLEAR = 0x14
	// clearAll clears the timeout, boot source and interrupt status (bit 0)
	// and, with the key 0x3b in bits 7:1, the event counter.
	clearAll = 0x3b<<1 | 1

	WDT_CTRL          = 0x0c
	CTRL_RESET_MODE   = 5
	CTRL_CLK_1MHZ     = 4
	CTRL_RESET_ENABLE = 1
	CTRL_ENABLE       = 0

	// WDT_RESET_MASK is the reset mask register of the AST2500. The AST2400
	// has it in the SCU, later SoCs have more blocks than fit in it.
	WDT_RESET_MASK = 0x1c
	// RESET_MASK_PWM resets the PWM and fan tachometer controller.
	RESET_MASK_PWM = 17
)

// counter frequency
const counterHz = 1_000_000

// ResetMode selects what a timeout resets.
type ResetMode uint32

const (
	// ResetSoC resets the SoC peripherals enabled in the reset mask
	// register, the ARM among them by default, and keeps the DRAM
	// controller running.
	ResetSoC ResetMode = 0b00
	// ResetFullChip resets the whole chip.
	ResetFullChip ResetMode = 0b01
	// ResetARM resets the ARM CPU only.
	ResetARM ResetMode = 0b10
)

// WDT represents a watchdog timer instance.
type WDT struct {
	// Base register of the timer (e.g. 0x1e785000 for WDT1, 0x1e785020 for
	// WDT2 and 0x1e785040 for WDT3).
	Base uint32
	// WriteDelay is how long to wait after each register write. The AST2700
	// needs it, otherwise a write can be lost.
	WriteDelay time.Duration
}

func (hw *WDT) write(offset uint32, val uint32) {
	reg.Write(hw.Base+offset, val)

	if hw.WriteDelay == 0 {
		return
	}

	for start := time.Now(); time.Since(start) < hw.WriteDelay; {
	}
}

// Start arms the watchdog to reset the chip, as per argument mode, unless
// [WDT.Kick] is called within the argument timeout, which is limited to
// about 71 minutes. A timeout expires once and disables the watchdog.
func (hw *WDT) Start(timeout time.Duration, mode ResetMode) {
	ticks := uint64(timeout) * counterHz / uint64(time.Second)
	ticks = min(ticks, math.MaxUint32)

	hw.write(WDT_RELOAD, uint32(ticks))
	hw.Kick()

	ctrl := uint32(mode)<<CTRL_RESET_MODE |
		1<<CTRL_CLK_1MHZ |
		1<<CTRL_RESET_ENABLE |
		1<<CTRL_ENABLE

	hw.write(WDT_CTRL, ctrl)
}

// ResetMask returns which blocks a [ResetSoC] of this watchdog resets, a bit for
// each (WDT1C). Only the AST2500 is supported.
func (hw *WDT) ResetMask() uint32 {
	return reg.Read(hw.Base + WDT_RESET_MASK)
}

// SetResetMask selects which blocks a [ResetSoC] of this watchdog resets. The
// selection survives the reset, only SRST# restores the default. Only the
// AST2500 is supported.
func (hw *WDT) SetResetMask(mask uint32) {
	hw.write(WDT_RESET_MASK, mask)
}

// Kick restarts the counter from the timeout set by [WDT.Start].
func (hw *WDT) Kick() {
	hw.write(WDT_RESTART, restartKey)
}

// Stop disables the watchdog.
func (hw *WDT) Stop() {
	ctrl := reg.Read(hw.Base + WDT_CTRL)
	hw.write(WDT_CTRL, ctrl&^(1<<CTRL_ENABLE))
	hw.write(WDT_CTRL, ctrl&^(1<<CTRL_ENABLE|1<<CTRL_RESET_ENABLE))
}

// TimedOut returns whether the counter timed out since the status (WDT10) was
// last cleared. That includes the timeout that reset the chip, as the status is
// not cleared by the resets the watchdogs cause.
func (hw *WDT) TimedOut() bool {
	return reg.Get(hw.Base+WDT_STATUS, STATUS_TIMEOUT)
}

// ClearTimeout clears the timeout status and its event counter (WDT14).
func (hw *WDT) ClearTimeout() {
	hw.write(WDT_CLEAR, clearAll)
}

// Remaining returns the time left before the timeout.
func (hw *WDT) Remaining() time.Duration {
	ticks := reg.Read(hw.Base + WDT_COUNTER)
	return time.Duration(ticks) * time.Second / counterHz
}

// Reset resets the chip, as per argument mode, within a millisecond. The
// function returns before the reset takes place.
func (hw *WDT) Reset(mode ResetMode) {
	hw.Start(time.Millisecond, mode)
}
