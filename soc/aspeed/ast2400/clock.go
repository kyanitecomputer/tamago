// ASPEED AST2400 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2400

import (
	"errors"
	"time"

	"github.com/usbarmory/tamago/internal/reg"
)

// SCU registers
const (
	SCU_PROTECTION = SCU_BASE + 0x00
	protectionKey  = 0x1688a8a8

	SCU_RESET_CTRL  = SCU_BASE + 0x04
	RESET_CTRL_MAC1 = 11
	RESET_CTRL_MAC2 = 12

	SCU_CLK_STOP   = SCU_BASE + 0x0c
	CLK_STOP_UART5 = 17
	CLK_STOP_MAC1  = 20
	CLK_STOP_MAC2  = 21

	SCU_REVISION_ID = SCU_BASE + 0x7c
	REVISION_ID_HW  = 16
)

// clock and reset sequence delays (SCU0C note)
const (
	macResetHold = 100 * time.Microsecond
	macClockWait = 10 * time.Millisecond
)

// ErrBadMAC is returned for a MAC index other than 1 or 2.
var ErrBadMAC = errors.New("ast2400: no such MAC")

// scuUnlock enables write access to SCU registers.
func scuUnlock() {
	reg.Write(SCU_PROTECTION, protectionKey)
}

// scuLock disables write access to SCU registers.
func scuLock() {
	reg.Write(SCU_PROTECTION, 0)
}

// EnableUART5Clock ensures the UART5 clock is running.
func EnableUART5Clock() {
	scuUnlock()
	defer scuLock()

	reg.Clear(SCU_CLK_STOP, CLK_STOP_UART5)
}

func macBits(index int) (reset, clkStop int, err error) {
	switch index {
	case 1:
		return RESET_CTRL_MAC1, CLK_STOP_MAC1, nil
	case 2:
		return RESET_CTRL_MAC2, CLK_STOP_MAC2, nil
	}

	return 0, 0, ErrBadMAC
}

// EnableMAC takes Ethernet MAC index (1 or 2) out of reset with its clock
// running, in the sequence required for a stopped clock.
//
// It sleeps, so it must not run before the scheduler does. The pins and clock
// delays (SCU48) of the MAC are the loader's to set.
func EnableMAC(index int) error {
	reset, clkStop, err := macBits(index)
	if err != nil {
		return err
	}

	scuUnlock()
	defer scuLock()

	reg.Set(SCU_RESET_CTRL, reset)
	time.Sleep(macResetHold)
	reg.Clear(SCU_CLK_STOP, clkStop)
	time.Sleep(macClockWait)
	reg.Clear(SCU_RESET_CTRL, reset)

	return nil
}

// DisableMAC puts Ethernet MAC index (1 or 2) back in reset and stops its
// clock.
func DisableMAC(index int) error {
	reset, clkStop, err := macBits(index)
	if err != nil {
		return err
	}

	scuUnlock()
	defer scuLock()

	reg.Set(SCU_RESET_CTRL, reset)
	reg.Set(SCU_CLK_STOP, clkStop)

	return nil
}

// MACEnabled reports whether Ethernet MAC index (1 or 2) is out of reset with
// its clock running.
func MACEnabled(index int) (bool, error) {
	reset, clkStop, err := macBits(index)
	if err != nil {
		return false, err
	}

	return !reg.Get(SCU_RESET_CTRL, reset) && !reg.Get(SCU_CLK_STOP, clkStop), nil
}
