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

// DMASize is the size of the memory region that [DMA] returns, one section of
// the MMU.
const DMASize = 1 << 20

// DMA returns memory for the descriptor rings and buffers of DMA engines such
// as the Ethernet MACs.
//
// The region lies just beyond the memory range of the runtime, below
// [Retained], and is therefore mapped by arm.CPU.InitMMU as strongly ordered
// memory: the CPU does not cache it, so the driver needs no cache maintenance
// before or after the engine accesses it. The engines address DRAM as the
// CPU does (the MMU mapping is flat), the address of the first byte is its bus
// address.
//
// The memory is not zeroed by the runtime, and a driver has to align what it
// places in it as the engine requires.
func DMA() []byte {
	base := uintptr(goos.RamStart) + uintptr(goos.RamSize)
	return unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), base)), DMASize)
}
