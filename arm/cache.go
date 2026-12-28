// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

// ARM cache register constants
const (
	ACTLR_SMP = 6
)

// defined in cache.s
func read_actlr() uint32
func write_actlr(aux uint32)
func cache_enable()
func cache_disable()
func cache_flush_data()
func cache_flush_instruction()
func data_sync_barrier()

// defined in cache_v5.s
func cache_enable_v5()
func cache_flush_data_v5()

// defined in cache_v6.s
func cache_invalidate_v6()
func cache_enable_v6()
func cache_flush_data_v6()
func cache_flush_instruction_v6()

// EnableSMP sets the SMP bit in Cortex-A7 Auxiliary Control Register, to
// enable coherent requests to the processor. This must be ensured before
// caches and MMU are enabled or any cache and TLB maintenance operations are
// performed (p115, Cortex™-A7 MPCore® Technical Reference Manual r0p5).
func (cpu *CPU) EnableSMP() {
	aux := read_actlr()
	aux |= 1 << ACTLR_SMP
	write_actlr(aux)
}

// EnableCache activates the ARM instruction and data caches, on ARMv5 and
// ARMv6 cores the caches are invalidated first as their state is unknown at
// reset, the MMU must be enabled for the data cache to be used.
func (cpu *CPU) EnableCache() {
	switch {
	case cpu.armv5:
		cache_enable_v5()
	case cpu.armv6:
		cache_invalidate_v6()
		cache_enable_v6()
	default:
		cache_enable()
	}
}

// DisableCache disables the ARM instruction and data caches.
func (cpu *CPU) DisableCache() {
	if cpu.armv5 || cpu.armv6 {
		cpu.FlushDataCache()
	}

	cache_disable()
}

// FlushDataCache flushes the ARM data cache.
func (cpu *CPU) FlushDataCache() {
	switch {
	case cpu.armv5:
		cache_flush_data_v5()
	case cpu.armv6:
		cache_flush_data_v6()
	default:
		cache_flush_data()
	}
}

// FlushInstructionCache flushes the ARM instruction cache.
func (cpu *CPU) FlushInstructionCache() {
	if cpu.armv6 {
		cache_flush_instruction_v6()
		return
	}

	cache_flush_instruction()
}

// FlushTLBs flushes the ARM Translation Lookaside Buffers.
func (cpu *CPU) FlushTLBs() {
	if cpu.armv5 {
		flush_tlb_v5()
		return
	}

	flush_tlb()
}

// DataSyncBarrier waits until all memory accesses before it are complete, which
// keeps those to memory shared with a DMA engine ahead of the register write
// that starts the engine.
func (cpu *CPU) DataSyncBarrier() {
	data_sync_barrier()
}
