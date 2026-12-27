// ASPEED AST2700 SoC support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2700

import (
	"strings"

	"github.com/usbarmory/tamago/internal/reg"
)

// Reset event logs of the CPU die SCU. Their flags are set by the event that
// reset the chip and stay set until software clears them.
const (
	// SCU_RESET_STATUS is the System Reset Event Log Set 0 (SCU0 050).
	SCU_RESET_STATUS = SCU_BASE + 0x50
	// SCU_RESET_STATUS_WDT is the System Reset Event Log Set 3 (SCU0 070),
	// the one of the watchdogs.
	SCU_RESET_STATUS_WDT = SCU_BASE + 0x70
)

// ResetStatus holds the reset flags of SCU0 050 in its lower and those of
// SCU0 070 in its upper half.
type ResetStatus uint64

// Reset flags. Each watchdog has four of them, one for each kind of reset it
// can cause.
const (
	// ResetPowerOn is set by the SRST# pin, that is by power-on.
	ResetPowerOn ResetStatus = 1 << 0
	// ResetExternal is set by the EXTRST# signal.
	ResetExternal ResetStatus = 1 << 1
	// ResetWDT0 is set by the timeout of watchdog 0.
	ResetWDT0 ResetStatus = 0xf << 32
	// ResetWDT1 is set by the timeout of watchdog 1.
	ResetWDT1 ResetStatus = 0xf << 36
	// ResetWDT2 is set by the timeout of watchdog 2.
	ResetWDT2 ResetStatus = 0xf << 40
	// ResetWDT3 is set by the timeout of watchdog 3.
	ResetWDT3 ResetStatus = 0xf << 44

	resetMask = ResetPowerOn | ResetExternal | ResetWDT0 | ResetWDT1 | ResetWDT2 | ResetWDT3
)

// ReadResetStatus returns the reset flags.
func ReadResetStatus() ResetStatus {
	s := ResetStatus(reg.Read(SCU_RESET_STATUS)) |
		ResetStatus(reg.Read(SCU_RESET_STATUS_WDT))<<32

	return s & resetMask
}

// ClearResetStatus clears the reset flags.
func ClearResetStatus() {
	mask := uint64(resetMask)

	scuUnlock()
	reg.Write(SCU_RESET_STATUS, uint32(mask))
	reg.Write(SCU_RESET_STATUS_WDT, uint32(mask>>32))
	scuLock()
}

// String returns the names of the set flags, joined with a plus sign.
func (s ResetStatus) String() string {
	var names []string

	for _, f := range []struct {
		flag ResetStatus
		name string
	}{
		{ResetPowerOn, "srst"},
		{ResetExternal, "extrst"},
		{ResetWDT0, "wdt0"},
		{ResetWDT1, "wdt1"},
		{ResetWDT2, "wdt2"},
		{ResetWDT3, "wdt3"},
	} {
		if s&f.flag != 0 {
			names = append(names, f.name)
		}
	}

	return strings.Join(names, "+")
}
