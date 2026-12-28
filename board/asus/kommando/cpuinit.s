// Asus Kommando BMC card support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build linkcpuinit

#include "textflag.h"

TEXT cpuinit(SB),NOSPLIT|NOFRAME,$0
	// enter System mode with interrupts masked
	WORD	$0xe321f0df	// msr CPSR_c, 0xdf

	// set stack pointer
	MOVW	runtime∕goos·RamStart(SB), R13
	MOVW	runtime∕goos·RamSize(SB), R1
	MOVW	runtime∕goos·RamStackOffset(SB), R2
	ADD	R1, R13
	SUB	R2, R13

	// ACTLR.SMP has to be set before the MMU is enabled
	MRC	15, 0, R0, C1, C0, 1
	ORR	$1<<6, R0
	MCR	15, 0, R0, C1, C0, 1

	// The runtime issues atomic operations before the SoC initialization
	// and nothing says that the DRAM has a global exclusive monitor.
	BL	github·com∕usbarmory∕tamago∕arm·enableEarlyMMU(SB)

	B	_rt0_tamago_start(SB)
