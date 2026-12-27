// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2400

import (
	"math"
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/reg"
)

// Timer controller registers and control register bits, the control of Timer 2
// is the one of Timer 1 shifted by 4 bits.
const (
	TIMER_T1_STATUS = TIMER_BASE + 0x00
	TIMER_T1_RELOAD = TIMER_BASE + 0x04
	TIMER_T1_MATCH1 = TIMER_BASE + 0x08
	TIMER_T1_MATCH2 = TIMER_BASE + 0x0c
	TIMER_T2_STATUS = TIMER_BASE + 0x10
	TIMER_T2_RELOAD = TIMER_BASE + 0x14
	TIMER_T2_MATCH1 = TIMER_BASE + 0x18
	TIMER_T2_MATCH2 = TIMER_BASE + 0x1c
	TIMER_CTRL      = TIMER_BASE + 0x30

	tmcT1En     = 1 << 0
	tmcT1_1MHz  = 1 << 1
	tmcT2En     = 1 << 4
	tmcT2_1MHz  = 1 << 5
	tmcT2OvfIRQ = 1 << 6

	tmcT2Mask = tmcT2En | tmcT2_1MHz | tmcT2OvfIRQ
)

const (
	// counter disabling the match interrupts
	tmcNoMatch = 0xffffffff

	// idleMaxNs bounds a single idle period, as nanotime must see the
	// 32-bit counter of Timer 1 wrap, which takes 4295 seconds.
	idleMaxNs = 1e9
	idleMaxUs = idleMaxNs / 1000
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

	reg.Write(TIMER_CTRL, 0)

	reg.Write(TIMER_T1_RELOAD, 0xffffffff)
	reg.Write(TIMER_T1_MATCH1, tmcNoMatch)
	reg.Write(TIMER_T1_MATCH2, tmcNoMatch)
	reg.Write(TIMER_T1_STATUS, 0xffffffff)
	nanotimeLast = 0xffffffff
	nanotimeHigh = 0

	reg.Write(TIMER_T2_MATCH1, tmcNoMatch)
	reg.Write(TIMER_T2_MATCH2, tmcNoMatch)

	reg.Write(TIMER_CTRL, tmcT1En|tmcT1_1MHz)
}

// initAlarm routes the interrupt of Timer 2, the alarm which wakes up the CPU
// from idle, to the VIC.
func initAlarm() {
	VIC.Register(TIMER2_IRQ, stopAlarm)
	VIC.EnableIRQ(TIMER2_IRQ)
}

// startAlarm raises the Timer 2 interrupt once after the argument number of
// microseconds, which must not be zero.
func startAlarm(us uint32) {
	ctrl := reg.Read(TIMER_CTRL) &^ tmcT2Mask

	// the counter is reloaded when disabled
	reg.Write(TIMER_CTRL, ctrl)
	reg.Write(TIMER_T2_RELOAD, us-1)
	reg.Write(TIMER_T2_STATUS, us-1)
	reg.Write(TIMER_CTRL, ctrl|tmcT2Mask)
}

// stopAlarm disarms Timer 2 and discards its interrupt.
func stopAlarm() {
	reg.Write(TIMER_CTRL, reg.Read(TIMER_CTRL)&^tmcT2Mask)
	VIC.ClearIRQ(TIMER2_IRQ)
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
	now := reg.Read(TIMER_T1_STATUS)
	if now > nanotimeLast {
		nanotimeHigh += uint64(math.MaxUint32) + 1
	}
	nanotimeLast = now
	elapsed := nanotimeHigh + uint64(math.MaxUint32-now)
	return int64(elapsed * 1000)
}
