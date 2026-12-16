// ARM processor support
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package arm

import (
	"math"
	"runtime/goos"
)

// defined in cache_v6.s
func cache_invalidate_v6()
func cache_enable_v6()
func cache_flush_data_v6()
func cache_flush_instruction_v6()

// CPU6 instance for ARMv6 cores (e.g. ARM1176JZ-S), which have no cache level
// ID registers and maintain caches through CP15 c7 operations.
type CPU6 struct {
	CPU
}

// EnableCache activates the ARM instruction and data caches, which are
// invalidated first.
func (cpu *CPU6) EnableCache() {
	cache_invalidate_v6()
	cache_enable_v6()
}

// DisableCache disables the ARM instruction and data caches.
func (cpu *CPU6) DisableCache() {
	cache_flush_data_v6()
	cache_disable()
}

// FlushDataCache flushes the ARM data cache.
func (cpu *CPU6) FlushDataCache() {
	cache_flush_data_v6()
}

// FlushInstructionCache flushes the ARM instruction cache.
func (cpu *CPU6) FlushInstructionCache() {
	cache_flush_instruction_v6()
}

// ConfigureMMU is [CPU.ConfigureMMU] with ARMv6 cache maintenance.
func (cpu *CPU6) ConfigureMMU(start, end, alias, flags uint32) {
	cpu.configureMMU(start, end, alias, flags, cpu.FlushDataCache)
}

// SetAccessPermissions is [CPU.SetAccessPermissions] with ARMv6 cache
// maintenance.
func (cpu *CPU6) SetAccessPermissions(start, end, ap, domain uint32) {
	cpu.setAccessPermissions(start, end, ap, domain, cpu.FlushDataCache)
}

// SetAttributes is [CPU.SetAttributes] with ARMv6 cache maintenance.
func (cpu *CPU6) SetAttributes(start, end, flags uint32) {
	cpu.setAttributes(start, end, flags, cpu.FlushDataCache)
}

// SetAttribute is [CPU.SetAttribute] with ARMv6 cache maintenance.
func (cpu *CPU6) SetAttribute(start, end, mask, val uint32) {
	cpu.updateMMU(start, end, 0, int(mask), val, cpu.FlushDataCache)
}

// WaitInterrupt suspends execution until an interrupt is received, which
// wakes the processor even when IRQs are masked.
//
// It waits through the CP15 operation, as the WFI hint instruction might not
// halt the core.
func (cpu *CPU6) WaitInterrupt() {
	wfi_v6()
}

// DefaultIdleGovernor is the default CPU idle time management function.
func (cpu *CPU6) DefaultIdleGovernor(pollUntil int64) {
	if pollUntil == math.MaxInt64 {
		cpu.WaitInterrupt()
	}
}

// Init performs initialization of an ARMv6 core instance, see [CPU.Init].
func (cpu *CPU6) Init() {
	cpu.CPU.Init()
	goos.Idle = cpu.DefaultIdleGovernor
}
