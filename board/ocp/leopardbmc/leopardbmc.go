// OCP Leopard BMC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

// Package leopardbmc provides hardware initialization for the ASPEED AST1250
// baseboard management controller (ARM926EJ-S) of the OCP Leopard server.
//
// A loader, such as fstart, initializes the DRAM, configures the UART5
// console (115200 8N1) and enters the ELF in System or Supervisor mode with
// the MMU off. Build with:
//
//	GOOS=tamago GOOSPKG=github.com/usbarmory/tamago GOARCH=arm GOARM=5 \
//	  ${TAMAGO} build -ldflags "-T 0x40010000 -R 0x1000" main.go
//
// The `palmetto-bmc` machine of QEMU, an AST2400, runs it as well.
//
// This package is only meant to be used with `GOOS=tamago GOARCH=arm` as
// supported by the TamaGo framework for bare metal Go, see
// https://github.com/usbarmory/tamago.
package leopardbmc

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/aspeed/ast2400"
)

// Peripheral instances re-exported for application convenience.
var (
	ARM   = ast2400.ARM
	UART5 = ast2400.UART5
	VIC   = ast2400.VIC
	WDT1  = ast2400.WDT1
)

// Init takes care of the lower level SoC initialization triggered early in
// runtime setup (post Go-World start). The console keeps the loader's
// configuration.
//
//go:linkname Init runtime/goos.Hwinit1
func Init() {
	ast2400.Init()
}
