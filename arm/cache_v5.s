// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// ARMv5 cache maintenance (e.g. ARM926EJ-S), see cache.go.
//
// ARMv5 has no barriers but the drain of the write buffer, and no operation on
// the whole data cache but its invalidation: cleaning it tests one line at a
// time until none is dirty (ARM926EJ-S Technical Reference Manual r0p5, 2.3.8).

// func cache_enable_v5()
TEXT ·cache_enable_v5(SB),$0
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C7, 0		// invalidate both caches
	MCR	15, 0, R0, C7, C10, 4		// drain write buffer
	MRC	15, 0, R1, C1, C0, 0
	ORR	$1<<12, R1			// Enable I-cache
	ORR	$1<<2, R1			// Enable D-cache
	MCR	15, 0, R1, C1, C0, 0
	RET

// func cache_flush_data_v5()
TEXT ·cache_flush_data_v5(SB),$0
line:
	WORD	$0xee17ff7e			// mrc p15, 0, APSR_nzcv, c7, c14, 3
	B.NE	line
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C10, 4		// drain write buffer
	RET
