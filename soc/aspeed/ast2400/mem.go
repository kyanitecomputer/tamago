// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkramstart

package ast2400

import (
	_ "unsafe"
)

// The exception vector table, the MMU translation tables and the exception
// stack are at the start of SDRAM.
//
//go:linkname ramStart runtime/goos.RamStart
var ramStart uint32 = 0x40000000

//go:linkname ramStackOffset runtime/goos.RamStackOffset
var ramStackOffset uint32 = 0x100000 // 1 MB
