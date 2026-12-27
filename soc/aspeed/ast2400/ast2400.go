// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package ast2400 provides support to Go bare metal unikernels written using
// the TamaGo framework on the ASPEED AST2400 SoC family (ARM926EJ-S, ARMv5),
// which includes the AST1250.
//
// The package implements initialization and drivers for the AST2400 SoC,
// adopting the following reference specifications:
//   - AST2400/AST1250 A1 Datasheet v1.4 (Dec 2015)
//
// A loader initializes SDRAM, which starts at goos.RamStart = 0x40000000,
// and enters the image there; the linker text base is 0x40010000. Address 0
// stays the SPI flash.
//
// Init enables the MMU and the caches: RAM is write-back memory, everything
// else is not cached. The exception vectors move to 0xffff0000 with it (see
// arm.CPU.InitMMU), an earlier exception runs into the flash.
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
//	GOOS=tamago GOARCH=arm GOARM=5
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package ast2400

import (
	"github.com/usbarmory/tamago/arm"
	"github.com/usbarmory/tamago/soc/aspeed/intc"
	"github.com/usbarmory/tamago/soc/aspeed/uart"
	"github.com/usbarmory/tamago/soc/aspeed/wdt"
)

// Peripheral registers
const (
	// Ethernet MACs
	MAC1_BASE = 0x1e660000
	MAC2_BASE = 0x1e680000

	// Vectored Interrupt Controller
	VIC_BASE = 0x1e6c0000

	// System Control Unit
	SCU_BASE = 0x1e6e2000

	// Timer Controller
	TIMER_BASE = 0x1e782000

	// UART5, the BMC debug console
	UART5_BASE = 0x1e784000

	// Watchdog timers
	WDT1_BASE = 0x1e785000
	WDT2_BASE = 0x1e785020
)

// Interrupts
const (
	UART5_IRQ  = 10
	TIMER1_IRQ = 16
	TIMER2_IRQ = 17
)

// Peripheral instances
var (
	// ARM core
	ARM = &arm.CPU{}

	// Vectored Interrupt Controller
	VIC = &intc.INTC{
		Base: VIC_BASE,
	}

	// Watchdog timer 1
	WDT1 = &wdt.WDT{Base: WDT1_BASE}

	// Watchdog timer 2, armed by a strap to boot from the second flash
	WDT2 = &wdt.WDT{Base: WDT2_BASE}

	// UART5 is the primary console UART (16550-compatible, 115200-8N1).
	UART5 = &uart.UART{
		Index: 5,
		Base:  UART5_BASE,
	}
)
