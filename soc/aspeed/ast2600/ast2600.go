// ASPEED AST2600 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package ast2600 provides support to Go bare metal unikernels written using
// the TamaGo framework on the ASPEED AST2600 SoC (dual-core Cortex-A7).
//
// The package implements initialization and drivers for the AST2600 SoC,
// adopting the following reference specifications:
//   - AST2600 A3 Datasheet v1.6 (Jul 2024)
//
// A loader initializes SDRAM, which starts at goos.RamStart = 0x80000000, parks
// the second core and enters the image there; the linker text base is
// 0x80010000.
//
// The runtime idles the CPU until its next timer deadline: Timer 2 is armed as
// one-shot alarm and the CPU waits for an interrupt. Interrupts are otherwise
// serviced by the application, through the GIC and ARM instances:
//
//	GIC.SetInterruptTarget(irq, 1)
//	GIC.EnableInterrupt(irq)
//	go ARM.ServiceInterrupts(func() { handle(GIC.GetInterrupt()) })
//
// crypto/rand is fed by the SCU random number generator, hashed and checked by
// health tests. Init runs the startup tests, if they fail crypto/rand panics
// instead of returning weak data and RNGError tells why.
//
// Build with:
//
//	GOOS=tamago GOARCH=arm GOARM=7,softfloat
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package ast2600

import (
	"github.com/usbarmory/tamago/arm"
	"github.com/usbarmory/tamago/arm/gic"
	"github.com/usbarmory/tamago/soc/aspeed/uart"
	"github.com/usbarmory/tamago/soc/aspeed/wdt"
)

// Watchdog timer register blocks (AST2600 datasheet, chapter 46).
const (
	WDT1_BASE = 0x1e785000
	wdtStride = 0x40
)

// SiliconRevision holds the hardware revision read from SCU014 bits[23:16].
// Populated during init(). Values: 0x00=A0, 0x01=A1, 0x02=A2, 0x03=A3.
var SiliconRevision uint32

// ARM processor instance.
var ARM = &arm.CPU{}

// GIC is the ARM Generic Interrupt Controller (GICv2).
// Base is the private peripheral space base (GICD at Base+0x1000, GICC at Base+0x2000).
var GIC = &gic.GIC{
	Base: GIC_BASE,
}

// SCU is the System Control Unit peripheral accessor (chiptool-generated type).
var SCU = &Scu{Base: uintptr(SCU_BASE)}

// Watchdog timers.
var (
	WDT1 = &wdt.WDT{Base: WDT1_BASE}
	WDT2 = &wdt.WDT{Base: WDT1_BASE + wdtStride}
	WDT3 = &wdt.WDT{Base: WDT1_BASE + 2*wdtStride}
	WDT4 = &wdt.WDT{Base: WDT1_BASE + 3*wdtStride}
)

// UART5 is the primary console UART (16550-compatible, 115200-8N1).
var UART5 = &uart.UART{
	Index: 5,
	Base:  UART5_BASE,
}

// TIMER is the Timer Controller peripheral accessor (chiptool-generated type).
// Uses the chiptool-generated Timer struct (Base uintptr) for nanotime since
// nanotime is called before Go world start and must use only static initialization.
var TIMER = &Timer{Base: uintptr(TIMER_BASE)}
