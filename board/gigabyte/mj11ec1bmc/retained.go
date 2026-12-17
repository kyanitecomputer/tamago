// Gigabyte MJ11-EC1 BMC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package mj11ec1bmc

import (
	"runtime/goos"
	"unsafe"
)

// RetainedSize is the size of the memory region that [Retained] returns, one
// section of the MMU.
const RetainedSize = 1 << 20

// Retained returns memory that the runtime does not use, for data that has to
// survive a watchdog reset, such as a crash record.
//
// The region is the last MiB of the DRAM that the loader leaves usable, above
// [DMA]. The watchdog resets the SoC without the SDRAM controller (the default
// reset mask of WDT1 leaves it out), so the contents stay as long as the loader
// does not write them, which the application has to check: a loader that trains
// DRAM or initialises its ECC on every boot overwrites them.
//
// It lies beyond the memory range of the runtime and is therefore mapped by
// arm.CPU.InitMMU as strongly ordered memory: stores reach the DRAM at once,
// with no cache to clean before a reset.
func Retained() []byte {
	base := uintptr(goos.RamStart) + uintptr(goos.RamSize) + DMASize
	return unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), base)), RetainedSize)
}
