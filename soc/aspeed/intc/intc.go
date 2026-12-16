// ASPEED VIC interrupt controller driver for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package intc implements a driver for the ASPEED VIC (Vectored Interrupt
// Controller) present on AST2400 and AST2500 SoCs, adopting the following
// reference specifications:
//   - AST2500/AST2520 A2 Datasheet v1.8 (Jul 2020), chapter 20
//
// The VIC routes up to 64 sources to the ARM IRQ or FIQ input, each source has
// a hardwired trigger type: level sensitive sources follow their peripheral,
// edge triggered ones (e.g. the timers) are latched by the VIC until cleared.
//
// IRQs 0-31 are accessed through the legacy register mapping at the VIC base,
// IRQs 32-63 through the high words of the new mapping at offset 0x80.
//
// Interrupts are serviced by the application as follows, in a goroutine that
// the IRQ exception wakes up:
//
//	VIC.Register(irq, handler)
//	VIC.EnableIRQ(irq)
//	go cpu.ServiceInterrupts(VIC.Service)
//
// Note: AST2600 uses an ARM GIC instead (arm/gic package).
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package intc

import (
	"math/bits"

	"github.com/usbarmory/tamago/internal/reg"
)

// IRQs is the number of interrupt sources.
const IRQs = 64

// irqsPerBank is the number of interrupt sources of each register word.
const irqsPerBank = 32

// bank holds the VIC register offsets of 32 interrupt sources, the low word
// uses the legacy mapping and the high one the new mapping.
type bank struct {
	status    uint32 // IRQ status, after masking
	enable    uint32 // interrupt enable (write 1 to set)
	disable   uint32 // interrupt enable clear (write 1 to clear)
	soft      uint32 // software interrupt (write 1 to set)
	softClear uint32 // software interrupt clear (write 1 to clear)
	sense     uint32 // trigger type, 1 for level and 0 for edge
	edgeClear uint32 // edge detection clear (write 1 to clear)
	route     uint32 // interrupt selection, 0 for IRQ and 1 for FIQ
}

var banks = [IRQs / irqsPerBank]bank{
	{
		status:    0x00,
		enable:    0x10,
		disable:   0x14,
		soft:      0x18,
		softClear: 0x1c,
		sense:     0x24,
		edgeClear: 0x38,
		route:     0x0c,
	},
	{
		status:    0x84,
		enable:    0xa4,
		disable:   0xac,
		soft:      0xb4,
		softClear: 0xbc,
		sense:     0xc4,
		edgeClear: 0xdc,
		route:     0x9c,
	},
}

// INTC represents an ASPEED VIC instance.
type INTC struct {
	// Base address of the VIC (0x1e6c0000).
	Base uint32

	handlers [IRQs]func()
}

func (hw *INTC) locate(n int) (b bank, mask uint32) {
	if n < 0 || n >= IRQs {
		panic("invalid VIC interrupt source")
	}

	return banks[n/irqsPerBank], 1 << uint(n%irqsPerBank)
}

// Init disables all interrupt sources, routes them to IRQ and discards stale
// edge detections.
func (hw *INTC) Init() {
	for _, b := range banks {
		reg.Write(hw.Base+b.disable, 0xffffffff)
		reg.Write(hw.Base+b.route, 0)
		reg.Write(hw.Base+b.softClear, 0xffffffff)
		reg.Write(hw.Base+b.edgeClear, 0xffffffff)
	}
}

// Register sets the function called by Service when interrupt source n is
// active, it does not enable the source.
func (hw *INTC) Register(n int, handler func()) {
	hw.locate(n)
	hw.handlers[n] = handler
}

// EnableIRQ enables forwarding of interrupt source n to the CPU.
func (hw *INTC) EnableIRQ(n int) {
	b, mask := hw.locate(n)

	// an old edge detection would take effect as soon as enabled (VIC38)
	hw.clear(b, mask)
	reg.Write(hw.Base+b.enable, mask)
}

// DisableIRQ disables forwarding of interrupt source n.
func (hw *INTC) DisableIRQ(n int) {
	b, mask := hw.locate(n)
	reg.Write(hw.Base+b.disable, mask)
}

// ClearIRQ clears the edge detection and the software interrupt of source n,
// level sensitive sources stay active until their peripheral releases them.
func (hw *INTC) ClearIRQ(n int) {
	b, mask := hw.locate(n)
	hw.clear(b, mask)
}

func (hw *INTC) clear(b bank, mask uint32) {
	reg.Write(hw.Base+b.softClear, mask)
	reg.Write(hw.Base+b.edgeClear, mask)
}

// TriggerIRQ raises source n by software, the VIC forwards it if enabled.
func (hw *INTC) TriggerIRQ(n int) {
	b, mask := hw.locate(n)
	reg.Write(hw.Base+b.soft, mask)
}

// LevelSensitive returns whether source n is level sensitive, rather than edge
// triggered.
func (hw *INTC) LevelSensitive(n int) bool {
	b, mask := hw.locate(n)
	return reg.Read(hw.Base+b.sense)&mask != 0
}

// CurrentIRQ returns the lowest-numbered active, enabled interrupt, or -1 if
// no interrupt is pending.
func (hw *INTC) CurrentIRQ() int {
	for i, b := range banks {
		if status := reg.Read(hw.Base + b.status); status != 0 {
			return i*irqsPerBank + bits.TrailingZeros32(status)
		}
	}

	return -1
}

// Service calls the handler of every interrupt source active when it is
// called, it is meant as argument of the ServiceInterrupts method of the ARM
// CPU instance. Sources which become active meanwhile raise a new IRQ.
//
// Edge detections and software interrupts are cleared before the handler
// runs, level sensitive sources must be released by their handler. A source
// without handler is disabled, as it could not be released.
func (hw *INTC) Service() {
	for i, b := range banks {
		status := reg.Read(hw.Base + b.status)

		for status != 0 {
			n := i*irqsPerBank + bits.TrailingZeros32(status)
			status &= status - 1

			hw.ClearIRQ(n)

			if handler := hw.handlers[n]; handler != nil {
				handler()
			} else {
				hw.DisableIRQ(n)
			}
		}
	}
}
