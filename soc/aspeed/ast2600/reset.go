// ASPEED AST2600 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2600

import (
	"strings"

	"github.com/usbarmory/tamago/internal/reg"
)

// SCU_RESET_STATUS is the System Reset Event Log Register Set 2-1 (SCU074). Its
// flags are set by the event that reset the chip and stay set until software
// clears them.
const SCU_RESET_STATUS = SCU_BASE + 0x74

// ResetStatus holds the reset flags of SCU074.
type ResetStatus uint32

// Reset flags. Each watchdog has four of them, one for each kind of reset it
// can cause.
const (
	// ResetPowerOn is set by the SRST# pin, that is by power-on.
	ResetPowerOn ResetStatus = 1 << 0
	// ResetExternal is set by the EXTRST# signal.
	ResetExternal ResetStatus = 1 << 1
	// ResetWDT1 is set by the timeout of watchdog 1.
	ResetWDT1 ResetStatus = 0xf << 16
	// ResetWDT2 is set by the timeout of watchdog 2.
	ResetWDT2 ResetStatus = 0xf << 20
	// ResetWDT3 is set by the timeout of watchdog 3.
	ResetWDT3 ResetStatus = 0xf << 24
	// ResetWDT4 is set by the timeout of watchdog 4.
	ResetWDT4 ResetStatus = 0xf << 28

	resetMask = ResetPowerOn | ResetExternal | ResetWDT1 | ResetWDT2 | ResetWDT3 | ResetWDT4
)

// ReadResetStatus returns the reset flags.
func ReadResetStatus() ResetStatus {
	return ResetStatus(reg.Read(SCU_RESET_STATUS)) & resetMask
}

// ClearResetStatus clears the reset flags.
func ClearResetStatus() {
	scuUnlock()
	reg.Write(SCU_RESET_STATUS, uint32(resetMask))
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
		{ResetWDT1, "wdt1"},
		{ResetWDT2, "wdt2"},
		{ResetWDT3, "wdt3"},
		{ResetWDT4, "wdt4"},
	} {
		if s&f.flag != 0 {
			names = append(names, f.name)
		}
	}

	return strings.Join(names, "+")
}
