// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// ARMv6 wait for interrupt (e.g. ARM1176JZ-S), see irq.go.

// func wfi_v6()
TEXT ·wfi_v6(SB),$0
	// wait until an interrupt is received in low-power state
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C0, 4
	RET
