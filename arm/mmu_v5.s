// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

#include "textflag.h"

// func flush_tlb_v5()
TEXT ·flush_tlb_v5(SB),NOSPLIT,$0
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C10, 4		// drain write buffer
	MCR	15, 0, R0, C7, C5, 0		// invalidate I-cache
	MCR	15, 0, R0, C8, C7, 0		// invalidate TLBs
	RET

// func set_ttbr0_v5(addr uint32)
//
// ARMv5 has a single translation table base and ignores the execute-never bit.
// The exception vectors move to 0xffff0000, see CPU.InitMMU.
TEXT ·set_ttbr0_v5(SB),NOSPLIT,$0-4
	MOVW	addr+0(FP), R0
	MCR	15, 0, R0, C2, C0, 0

	// set Domain Access
	MOVW	$1, R0
	MCR	15, 0, R0, C3, C0, 0

	CALL	·flush_tlb_v5(SB)

	MRC	15, 0, R0, C1, C0, 0
	BIC	$1<<9 | 1<<8, R0		// no ROM and system protection
	ORR	$1<<13, R0			// high exception vectors
	ORR	$1, R0				// enable MMU
	MCR	15, 0, R0, C1, C0, 0

	// the prefetched instructions are the same with the flat mapping
	RET
