// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2400

import (
	"strings"

	"github.com/usbarmory/tamago/internal/reg"
)

// SCU_RESET_STATUS is the System Reset Control/Status Register (SCU3C). Its
// flags are set by the event that reset the chip and can be cleared by software
// after they were checked.
const SCU_RESET_STATUS = SCU_BASE + 0x3c

// ResetStatus holds the reset flags of SCU3C.
type ResetStatus uint32

// Reset flags.
const (
	// ResetPowerOn is set by the SRST# pin, that is by power-on.
	ResetPowerOn ResetStatus = 1 << 0
	// ResetWDT is set by the timeout of a watchdog, [wdt.WDT.TimedOut]
	// tells which one.
	ResetWDT ResetStatus = 1 << 1
	// ResetExternal is set by the EXTRST# signal.
	ResetExternal ResetStatus = 1 << 2

	resetMask = ResetPowerOn | ResetWDT | ResetExternal
)

// ReadResetStatus returns the reset flags. SRST# clears the watchdog and
// external flags when it sets the power-on flag, any other reset leaves the
// flags that earlier resets set: they accumulate until [ClearResetStatus].
func ReadResetStatus() ResetStatus {
	return ResetStatus(reg.Read(SCU_RESET_STATUS)) & resetMask
}

// ClearResetStatus clears all reset flags, so that the next reset shows only
// its own cause.
func ClearResetStatus() {
	scuUnlock()
	defer scuLock()

	reg.ClearN(SCU_RESET_STATUS, 0, int(resetMask))
}

// String returns the names of the flags set, separated by a plus sign.
func (s ResetStatus) String() string {
	var names []string

	for _, f := range []struct {
		flag ResetStatus
		name string
	}{
		{ResetPowerOn, "srst"},
		{ResetExternal, "extrst"},
		{ResetWDT, "wdt"},
	} {
		if s&f.flag != 0 {
			names = append(names, f.name)
		}
	}

	return strings.Join(names, "+")
}
