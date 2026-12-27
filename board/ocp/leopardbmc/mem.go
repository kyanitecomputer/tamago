// OCP Leopard BMC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkramsize

package leopardbmc

import _ "unsafe"

// The loader reports how much DRAM it found, the BMC is taken to have 128 MiB
// at 0x40000000: the AST1250 has no graphics that would use a part of it. The
// last two MiB are not given to the runtime, see [DMA] and [Retained].
//
//go:linkname ramSize runtime/goos.RamSize
var ramSize uint32 = 128<<20 - DMASize - RetainedSize
