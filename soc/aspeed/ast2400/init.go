// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2400

import (
	"runtime/goos"

	"github.com/usbarmory/tamago/arm"
	"github.com/usbarmory/tamago/internal/reg"
)

// Model returns the SoC name and silicon revision. The AST1250 has the
// revisions of the AST2400 and cannot be told from it.
func Model() string {
	switch reg.GetN(SCU_REVISION_ID, REVISION_ID_HW, 0xff) {
	case 0x00:
		return "AST2400 A0"
	case 0x01:
		return "AST2400 A1"
	case 0x02:
		return "AST2400 A2"
	default:
		return "AST2400 unknown"
	}
}

// Init takes care of the lower level initialization triggered early in runtime
// setup (post World start).
func Init() {
	if ARM.Mode() != arm.SYS_MODE {
		return
	}

	ARM.Init()
	goos.Idle = idle

	ARM.InitMMU()
	ARM.EnableCache()

	// interrupts stay masked, see the package documentation
	VIC.Init()

	EnableUART5Clock()
	initTimers()
	initAlarm()
	startRNG()
}
