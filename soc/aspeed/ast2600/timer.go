// ASPEED AST2600 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2600

import (
	"math"
	_ "unsafe"
)

const (
	// Timer control register, the control of Timer 2 is the one of Timer 1
	// shifted by 4 bits. Writes to it only set bits, those to its clear
	// register only clear them.
	tmcT1En     = 1 << 0
	tmcT1_1MHz  = 1 << 1
	tmcT2En     = 1 << 4
	tmcT2_1MHz  = 1 << 5
	tmcT2OvfIRQ = 1 << 6

	tmcT1Mask = 0xf << 0
	tmcT2Mask = 0xf << 4

	// interrupt status register
	tmcT2IRQ = 1 << 1
)

const (
	// counter disabling the match interrupts
	tmcNoMatch = 0xffffffff

	// idleMaxNs bounds a single idle period, as nanotime must see the
	// 32-bit counter of Timer 1 wrap, which takes 4295 seconds.
	idleMaxNs = 1e9
	idleMaxUs = idleMaxNs / 1000

	// alarmCPUs has the interrupt of Timer 2 delivered to the first core.
	alarmCPUs = 1 << 0
)

// nanotimeLast and nanotimeHigh provide software 64-bit extension of Timer 1.
// Must be package-level since nanotime is called before package init().
var nanotimeLast uint32
var nanotimeHigh uint64

var timersStarted bool

// idleNs is the time spent in [idle].
var idleNs int64

// initTimers starts Timer 1 as free-running 1 MHz countdown counter for
// nanotime. The runtime random number generator needs it before Init.
func initTimers() {
	if timersStarted {
		return
	}

	timersStarted = true

	TIMER.WriteCTRLCLR(tmcT1Mask | tmcT2Mask)

	TIMER.WriteT1RELOAD(0xffffffff)
	TIMER.WriteT1MATCH1(tmcNoMatch)
	TIMER.WriteT1MATCH2(tmcNoMatch)
	TIMER.WriteT1STATUS(0xffffffff)
	nanotimeLast = 0xffffffff
	nanotimeHigh = 0

	TIMER.WriteT2MATCH1(tmcNoMatch)
	TIMER.WriteT2MATCH2(tmcNoMatch)

	TIMER.WriteCTRL(tmcT1En | tmcT1_1MHz)
}

// initAlarm routes the interrupt of Timer 2, the alarm which wakes up the CPU
// from idle, to the GIC.
func initAlarm() {
	GIC.SetInterruptTarget(TIMER2_IRQ, alarmCPUs)
	GIC.EnableInterrupt(TIMER2_IRQ)
}

// startAlarm raises the Timer 2 interrupt once after the argument number of
// microseconds, which must not be zero.
func startAlarm(us uint32) {
	// the counter is reloaded when disabled
	TIMER.WriteCTRLCLR(tmcT2Mask)
	TIMER.WriteT2RELOAD(us - 1)
	TIMER.WriteT2STATUS(us - 1)
	// setting the bits of Timer 1 again has no effect on the SoC, but
	// emulators clear the bits that are not written
	TIMER.WriteCTRL(TIMER.ReadCTRL() | tmcT2En | tmcT2_1MHz | tmcT2OvfIRQ)
}

// stopAlarm disarms Timer 2 and discards its interrupt, which leaves the GIC
// with it.
func stopAlarm() {
	TIMER.WriteCTRLCLR(tmcT2Mask)
	TIMER.WriteIRQSTATUS(tmcT2IRQ)
}

// idle halts the CPU until the argument time, in nanoseconds on the nanotime
// clock, or any interrupt. It implements runtime/goos.Idle.
func idle(until int64) {
	start := nanotime()
	d := until - start
	us := int64(idleMaxUs)

	if d <= 0 {
		return
	} else if d < idleMaxNs {
		us = (d + 999) / 1000
	}

	startAlarm(uint32(us))
	ARM.WaitInterrupt()
	stopAlarm()

	idleNs += nanotime() - start
}

// IdleTime returns the cumulative time spent halted, in nanoseconds.
func IdleTime() int64 {
	return idleNs
}

//go:linkname nanotime runtime/goos.Nanotime
func nanotime() int64 {
	now := TIMER.ReadT1STATUS()
	if now > nanotimeLast {
		nanotimeHigh += uint64(math.MaxUint32) + 1
	}
	nanotimeLast = now
	elapsed := nanotimeHigh + uint64(math.MaxUint32-now)
	return int64(elapsed * 1000)
}
