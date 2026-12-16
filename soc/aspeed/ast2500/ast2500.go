// ASPEED AST2500 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package ast2500 provides support to Go bare metal unikernels written using
// the TamaGo framework on the ASPEED AST2500 SoC (ARM1176JZS, ARMv6).
//
// The package implements initialization and drivers for the AST2500 SoC,
// adopting the following reference specifications:
//   - AST2500/AST2520 A2 Datasheet v1.8 (Jul 2020)
//
// A loader initializes SDRAM, which starts at goos.RamStart = 0x80000000,
// and enters the image there; the linker text base is 0x80010000. The
// ARM1176JZS implements the Security Extensions and with them VBAR, which
// arm.CPU.Init points at RamStart: address 0 stays the SPI flash.
//
// The MMU is enabled before the runtime starts (cpuinit, see arm.earlyMMU) and
// Init maps it with arm.CPU.InitMMU and enables the caches: RAM is
// non-shareable write-back normal memory, everything else strongly ordered.
// LDREX/STREX on non-shareable memory use the local exclusive monitor, with
// the MMU off all accesses are strongly ordered and would need a global
// monitor the AST2500 lacks.
//
// The runtime idles the CPU until its next timer deadline: Timer 2 is armed as
// one-shot alarm and the CPU waits for an interrupt. Interrupts are otherwise
// serviced by the application, through the VIC and ARM instances:
//
//	VIC.Register(irq, handler)
//	VIC.EnableIRQ(irq)
//	go ARM.ServiceInterrupts(VIC.Service)
//
// crypto/rand is fed by the SCU random number generator, hashed and checked by
// health tests. Init runs the startup tests, if they fail crypto/rand panics
// instead of returning weak data and RNGError tells why.
//
// Build with:
//
//	GOOS=tamago GOARCH=arm GOARM=6,softfloat
//
// The ARM1176JZS has no VFP unit, which the softfloat option leaves disabled.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package ast2500

import (
	"github.com/usbarmory/tamago/arm"
	"github.com/usbarmory/tamago/soc/aspeed/intc"
	"github.com/usbarmory/tamago/soc/aspeed/uart"
	"github.com/usbarmory/tamago/soc/aspeed/wdt"
)

// Watchdog timer register blocks (AST2500 datasheet, chapter 41).
const (
	WDT1_BASE = 0x1e785000
	wdtStride = 0x20
)

// SiliconRevision holds the hardware revision read from SCU7C bits[23:16].
// Populated during init().
var SiliconRevision uint32

// ARM processor instance.
var ARM = &arm.CPU6{}

// VIC is the Vectored Interrupt Controller.
var VIC = &intc.INTC{
	Base: VIC_BASE,
}

// SCU is the System Control Unit peripheral accessor (chiptool-generated type).
var SCU = &Scu{Base: uintptr(SCU_BASE)}

// WDT1, WDT2 and WDT3 are the watchdog timers.
var (
	WDT1 = &wdt.WDT{Base: WDT1_BASE}
	WDT2 = &wdt.WDT{Base: WDT1_BASE + wdtStride}
	WDT3 = &wdt.WDT{Base: WDT1_BASE + 2*wdtStride}
)

// UART5 is the primary console UART (16550-compatible, 115200-8N1).
var UART5 = &uart.UART{
	Index: 5,
	Base:  UART5_BASE,
}

// TIMER is the Timer Controller peripheral accessor (chiptool-generated type).
// Uses the chiptool-generated Timer struct (Base uintptr) for nanotime since
// nanotime is called before Go world start and must avoid calling-convention
// issues with imported-struct methods.
var TIMER = &Timer{Base: uintptr(TIMER_BASE)}
