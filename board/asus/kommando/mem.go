// Asus Kommando BMC card support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkramsize

package kommando

import _ "unsafe"

// vgaSize is the most that the graphics of the host may have at the end of the
// DRAM. The straps set how much of it they do have.
const vgaSize = 64 << 20

// The card has 1 GiB of DRAM at 0x80000000, whose end belongs to the graphics
// of the host. Of the rest, the last two MiB are not given to the runtime, see
// [DMA] and [Retained].
//
//go:linkname ramSize runtime/goos.RamSize
var ramSize uint32 = 1<<30 - vgaSize - DMASize - RetainedSize
