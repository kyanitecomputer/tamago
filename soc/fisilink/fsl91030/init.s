// Fisilink FSL91030 hardware boot initialization (linkcpuinit)
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.
//
// This file overrides the default riscv64 cpuinit when built with the
// 'linkcpuinit' build tag, performing the hardware initialization (DDR,
// cache, QSPI clock, FPU, stack) that a first-stage boot loader would
// otherwise do. It suits loading the image directly into DRAM (e.g. via
// JTAG); for NOR boot a relocating stage is required instead.
//
// The register addresses and values written to the DDR controller and QSPI0
// come from Nuclei's freeloader for the FSL91030M; they are hardware facts and
// are expressed here as our own table (initTable) replayed by a short loop.
// The DDR timing values have no documented bit-level meaning, so the registers
// carry positional names (TIMING0, REG0, ...).
//
// Sequence: disable cache, initialize DDR, configure the QSPI0 clock,
// enable cache, disable interrupts and enable the FPU, set the stack to the
// top of DRAM and jump to the runtime entry. No stack is available during
// DDR init; the table loop uses only T1-T5.

//go:build linkcpuinit

#include "textflag.h"

// Nuclei vendor-specific machine cache control CSR (mcache_ctl, 0x7ca) is
// unknown to the Go assembler, so accesses to it are WORD-encoded below:
//   csrrs x0, 0x7ca, t0 = 0x7ca2a073
//   csrrc x0, 0x7ca, t0 = 0x7ca2b073
#define MCACHE_CTL_IC_EN 0  // bit 0:  instruction cache enable
#define MCACHE_CTL_DC_EN 16 // bit 16: data cache enable

// DDR controller (offsets relative to DDR_BASE)
#define DDR_BASE          0x10019000
#define DDR_STATUS        20  // status register
#define DDR_STATUS_READY  1   // bit 1: controller ready
#define DDR_MODE          512
#define DDR_CTRL          516
#define DDR_CTRL_INIT     0   // bit 0: trigger initialization
#define DDR_CTRL_DONE     8   // bit 8: initialization done
#define DDR_TIMING0       520
#define DDR_TIMING1       524
#define DDR_TIMING2       528
#define DDR_TIMING3       532
#define DDR_TIMING4       536
#define DDR_TIMING5       540
#define DDR_TIMING6       544
#define DDR_TIMING7       548
#define DDR_TIMING8       552
#define DDR_TIMING9       556
#define DDR_TIMINGA       560
#define DDR_TIMINGB       564
#define DDR_TIMINGC       568
#define DDR_TIMINGD       572
#define DDR_REG0          608
#define DDR_REG1          624
#define DDR_REG2          628
#define DDR_REG3          632
#define DDR_REG4          680
#define DDR_REG5          684
#define DDR_REG6          816
#define DDR_REG7          824

// QSPI0 controller
#define QSPI0_BASE        0x10014000
#define QSPI0_SCKDIV      100 // serial clock divider register (SCKDIV = 0x130009)

// MSTATUS bits
#define MSTATUS_LOW_MASK  0x7fff // MSTATUS[14:0]: interrupt-enable and FS bits
#define MSTATUS_FS_INITIAL 13    // FS field low bit: 0b01 = Initial (FPU on)

// Bring-up script, in order: 16-byte entries of (u64 address, u32 value or
// mask, u32 kind). An INIT_WRITE entry stores the value, an INIT_WAIT entry
// spins until a bit of the mask reads back set.
#define INIT_WRITE 0
#define INIT_WAIT  1

#define INIT(n, addr, val, kind) \
	DATA	initTable<>+(n*16)(SB)/8, $(addr); \
	DATA	initTable<>+(n*16+8)(SB)/4, $(val); \
	DATA	initTable<>+(n*16+12)(SB)/4, $(kind)

// clear DDR_STATUS, then wait for the controller-ready bit
INIT(0, DDR_BASE+DDR_STATUS, 0, INIT_WRITE)
INIT(1, DDR_BASE+DDR_STATUS, 1<<DDR_STATUS_READY, INIT_WAIT)
// DDR_CTRL is cleared again after DDR_MODE, before the timing registers
INIT(2, DDR_BASE+DDR_MODE, 0x08009d03, INIT_WRITE)
INIT(3, DDR_BASE+DDR_CTRL, 0, INIT_WRITE)
INIT(4, DDR_BASE+DDR_TIMING0, 0x00041c70, INIT_WRITE)
INIT(5, DDR_BASE+DDR_TIMING1, 0x00000018, INIT_WRITE)
INIT(6, DDR_BASE+DDR_TIMING2, 0x80000054, INIT_WRITE)
INIT(7, DDR_BASE+DDR_TIMING3, 0x1f070a07, INIT_WRITE)
INIT(8, DDR_BASE+DDR_TIMING4, 0x11451212, INIT_WRITE)
INIT(9, DDR_BASE+DDR_TIMING5, 0x00002030, INIT_WRITE)
INIT(10, DDR_BASE+DDR_TIMING6, 0x00006f02, INIT_WRITE)
INIT(11, DDR_BASE+DDR_TIMING7, 0x00009999, INIT_WRITE)
INIT(12, DDR_BASE+DDR_TIMING8, 0x00000cb9, INIT_WRITE)
INIT(13, DDR_BASE+DDR_TIMING9, 0x00000000, INIT_WRITE)
INIT(14, DDR_BASE+DDR_TIMINGA, 0x90000004, INIT_WRITE)
INIT(15, DDR_BASE+DDR_TIMINGB, 0x03030303, INIT_WRITE)
INIT(16, DDR_BASE+DDR_TIMINGC, 0x03030303, INIT_WRITE)
INIT(17, DDR_BASE+DDR_TIMINGD, 0x00040013, INIT_WRITE)
INIT(18, DDR_BASE+DDR_REG0, 0x00000008, INIT_WRITE)
INIT(19, DDR_BASE+DDR_REG1, 0x000000ff, INIT_WRITE)
INIT(20, DDR_BASE+DDR_REG2, 0x00002222, INIT_WRITE)
INIT(21, DDR_BASE+DDR_REG3, 0x00009999, INIT_WRITE)
INIT(22, DDR_BASE+DDR_REG4, 0x00003e80, INIT_WRITE)
INIT(23, DDR_BASE+DDR_REG5, 0x00061a80, INIT_WRITE)
INIT(24, DDR_BASE+DDR_REG6, 0x00007777, INIT_WRITE)
INIT(25, DDR_BASE+DDR_REG7, 0x00000005, INIT_WRITE)
// trigger DDR initialization (written twice, as the previous code did), then
// wait for the init-done bit
INIT(26, DDR_BASE+DDR_CTRL, 1<<DDR_CTRL_INIT, INIT_WRITE)
INIT(27, DDR_BASE+DDR_CTRL, 1<<DDR_CTRL_INIT, INIT_WRITE)
INIT(28, DDR_BASE+DDR_CTRL, 1<<DDR_CTRL_DONE, INIT_WAIT)
// QSPI0 clock divider
INIT(29, QSPI0_BASE+QSPI0_SCKDIV, 0x00130009, INIT_WRITE)
// terminator: address 0
INIT(30, 0, 0, INIT_WRITE)
GLOBL	initTable<>(SB), RODATA, $(31*16)

TEXT cpuinit(SB),NOSPLIT|NOFRAME,$0
	// disable I/D cache before DDR init
	MOV	$(1<<MCACHE_CTL_IC_EN | 1<<MCACHE_CTL_DC_EN), T0
	WORD	$0x7ca2b073	// csrrc x0, CSR_MCACHE_CTL, t0

	// DDR and QSPI0 bring-up: replay the table at initTable
	MOV	$initTable<>(SB), T1
next:
	MOV	0(T1), T2	// register address, 0 ends the table
	BEQ	T2, X0, done
	MOVW	8(T1), T3	// value to store, or mask to wait for
	MOVW	12(T1), T4	// INIT_WRITE or INIT_WAIT
	BNE	T4, X0, wait
	MOVW	T3, 0(T2)
	JMP	step
wait:
	MOVW	0(T2), T5
	AND	T3, T5, T5
	BEQ	T5, X0, wait	// spin until a masked bit is set
step:
	ADD	$16, T1
	JMP	next
done:

	// enable I/D cache
	MOV	$(1<<MCACHE_CTL_IC_EN | 1<<MCACHE_CTL_DC_EN), T0
	WORD	$0x7ca2a073	// csrrs x0, CSR_MCACHE_CTL, t0

	// disable interrupts and enable the FPU
	MOV	$0, T0
	CSRRW	T0, SIE, ZERO
	CSRRW	T0, MIE, ZERO
	// clear MSTATUS[14:0] (interrupt-enable and FS bits) ...
	MOV	$MSTATUS_LOW_MASK, T0
	CSRRC	T0, MSTATUS, ZERO
	// ... then set FS = 0b01 (Initial) to enable the FPU
	MOV	$(1<<MSTATUS_FS_INITIAL), T0
	CSRRS	T0, MSTATUS, ZERO

	// set the stack to the top of DRAM and jump to the runtime entry
	MOV	runtime∕goos·RamStart(SB), X2
	MOV	runtime∕goos·RamSize(SB), T1
	MOV	runtime∕goos·RamStackOffset(SB), T2
	ADD	T1, X2
	SUB	T2, X2

	JMP	_rt0_tamago_start(SB)
