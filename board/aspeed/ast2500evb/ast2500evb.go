// ASPEED AST2500EVB board support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package ast2500evb provides hardware initialization for the ASPEED
// AST2500 Evaluation Board (ARM1176JZS ARMv6, 512 MB DDR3).
//
// Build with:
//
//	GOOS=tamago GOARCH=arm GOARM=6,softfloat \
//	  go tool tamago build \
//	    -tags linkcpuinit \
//	    -ldflags "-T 0x80010000 -R 0x1000" \
//	    ./cmd/myapp
//
// The linker text base is 0x80010000 (SDRAM, goos.RamStart = 0x80000000) so
// QEMU can load the ELF into physical SDRAM. VBAR points the exception
// vectors at RamStart.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package ast2500evb

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/aspeed/ast2500"
)

// Peripheral instances re-exported for application convenience.
var (
	UART5 = ast2500.UART5
	VIC   = ast2500.VIC
	ARM   = ast2500.ARM
	WDT1  = ast2500.WDT1
)

// Init performs board-level hardware initialization triggered early in
// runtime setup (post Go-World start).
//
// The runtime idles the CPU on Timer 2. Applications service other interrupts
// by registering handlers with the VIC and running the interrupt service
// goroutine:
//
//	VIC.Register(irq, handler)
//	VIC.EnableIRQ(irq)
//	go ARM.ServiceInterrupts(VIC.Service)
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	ast2500.Init()
	ast2500.UART5.Init()
}
