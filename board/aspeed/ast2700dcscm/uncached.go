// ASPEED AST2700 DCSCM board support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2700dcscm

import (
	"runtime/goos"
	"unsafe"

	"github.com/usbarmory/tamago/arm64"
	"github.com/usbarmory/tamago/soc/aspeed/ast2700"
)

const (
	// DMASize is the size of the memory region that [DMA] returns.
	DMASize = 1 << 20
	// RetainedSize is the size of the memory region that [Retained] returns.
	RetainedSize = 1 << 20
)

// mapUncached maps the two regions above the memory of the runtime, together one
// block of the MMU, as memory that the CPU does not cache.
func mapUncached() {
	start := uint64(goos.RamStart) + uint64(goos.RamSize)

	ast2700.ARM.ConfigureMMU(start, start+DMASize+RetainedSize, 0,
		arm64.UncachedAttributes|arm64.TTE_BLOCK|arm64.TTE_EXECUTE_NEVER)
}

func region(offset uintptr, size int) []byte {
	base := uintptr(goos.RamStart) + uintptr(goos.RamSize) + offset
	return unsafe.Slice((*byte)(unsafe.Add(unsafe.Pointer(nil), base)), size)
}

// DMA returns memory for the descriptor rings and buffers of DMA engines such as
// the Ethernet MACs.
//
// The CPU does not cache it, so a driver needs no cache maintenance before or
// after the engine accesses it. The mapping is flat, the address of the first
// byte is its bus address.
//
// The memory is not zeroed by the runtime, and a driver has to align what it
// places in it as the engine requires.
func DMA() []byte {
	return region(0, DMASize)
}

// Retained returns memory that the runtime does not use, for data that has to
// survive a watchdog reset, such as a crash record.
//
// The region is the last MiB of the DRAM. The CPU does not cache it, so there is
// no cache to clean before a reset. Whether the contents survive depends on the
// BootMCU, which sets up the DRAM again on every boot, so the application has to
// check them.
func Retained() []byte {
	return region(DMASize, RetainedSize)
}
