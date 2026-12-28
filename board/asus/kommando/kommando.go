// Asus Kommando BMC card support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package kommando provides hardware initialization for the ASPEED AST2600
// (dual-core Cortex-A7) of the Asus Kommando, a BMC on a PCIe card.
//
// A loader, such as fstart, initializes the DRAM, configures the UART5
// console (115200 8N1), parks the second core and enters the ELF in System or
// Supervisor mode with the MMU off. Build with:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm GOARM=7,softfloat \
//	  ${TAMAGO} build -tags linkcpuinit -ldflags "-T 0x80010000 -R 0x1000" main.go
//
// The `ast2600-evb` machine of QEMU runs it as well.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package kommando

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/aspeed/ast2600"
)

// Peripheral instances re-exported for application convenience.
var (
	ARM   = ast2600.ARM
	UART5 = ast2600.UART5
	GIC   = ast2600.GIC
	WDT1  = ast2600.WDT1
)

// Init takes care of the lower level SoC initialization triggered early in
// runtime setup (post Go-World start). The console keeps the loader's
// configuration.
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	ast2600.Init()
}
