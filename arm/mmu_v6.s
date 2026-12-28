// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build arm.6

#include "textflag.h"

#define NOP	WORD	$0xe1a00000	// mov r0, r0

// Level 1 section descriptors (see mmu.go), execute-never for devices.
#define SECTION_MEMORY	0x40e	// AP=001, C, B, section
#define SECTION_DEVICE	0x412	// AP=001, XN, section

// func earlyMMU()
//
// ARMv6 cores (e.g. ARM1176JZ-S) enter with the MMU off, where all accesses
// are strongly ordered and LDREX/STREX can fail forever without a global
// exclusive monitor. As the runtime issues atomic operations before any
// initialization, called by cpuinit this function enables the MMU with a flat
// mapping of RAM as non-shareable normal memory, and of everything else as
// strongly ordered, with the caches off: CPU.InitMMU takes over later.
//
// It must run without stack, in System mode with interrupts masked.
TEXT ·earlyMMU(SB),NOSPLIT|NOFRAME,$0
	// ARMv7 cores usually have a global monitor and only need CPU.InitMMU
	MRC	15, 0, R0, C0, C0, 1		// Cache Type Register
	MOVW	R0>>29, R0
	CMP	$4, R0
	B.NE	enable
	RET
enable:
	B	·enableEarlyMMU(SB)

// func enableEarlyMMU()
//
// The part of earlyMMU after the check of the core, for boards with an ARMv7
// core and no global monitor for their RAM: the exclusive accesses to
// non-shareable memory only need the monitor of the core.
//
// It must run without stack, in System mode with interrupts masked.
TEXT ·enableEarlyMMU(SB),NOSPLIT|NOFRAME,$0
	// leave a loader MMU configuration alone
	MRC	15, 0, R0, C1, C0, 0
	TST	$1, R0
	B.NE	done

	// L1 table at the start of RAM, as in mmu.go
	MOVW	runtime∕goos·RamStart(SB), R4
	MOVW	runtime∕goos·RamSize(SB), R5
	ADD	R4, R5, R5
	ADD	$0x4000, R4, R6
	MOVW	R6, R9

	MOVW	$SECTION_MEMORY, R7
	MOVW	$SECTION_DEVICE, R8
	MOVW	$0, R0
section:
	CMP	R4, R0
	B.LO	device
	CMP	R5, R0
	B.HS	device
	ORR	R7, R0, R1
	B	store
device:
	ORR	R8, R0, R1
store:
	MOVW.P	R1, 4(R6)
	ADD	$0x100000, R0
	CMP	$0, R0
	B.NE	section

	// invalidate the instruction and branch target caches, the loader
	// might have left them enabled (see cache_flush_instruction_v6)
	MOVW	$0, R0
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	MCR	15, 0, R0, C7, C5, 0
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	NOP
	MCR	15, 0, R0, C7, C5, 6
	MCR	15, 0, R0, C7, C10, 4		// DSB
	MCR	15, 0, R0, C8, C7, 0		// invalidate TLBs

	MCR	15, 0, R9, C2, C0, 0		// TTBR0
	MCR	15, 0, R0, C2, C0, 2		// TTBCR, use TTBR0 only
	MOVW	$1, R1
	MCR	15, 0, R1, C3, C0, 0		// DACR, client for domain 0

	// enable the MMU, with the ARMv7 compatible translation table format
	MRC	15, 0, R1, C1, C0, 0
	ORR	$1<<23, R1
	ORR	$1, R1
	MCR	15, 0, R1, C1, C0, 0
	MCR	15, 0, R0, C7, C5, 4		// ISB
done:
	RET
