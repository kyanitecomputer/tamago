// ASPEED AST2500 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2500

import (
	"errors"
	"sync"
	"time"
)

// scuMu serializes SCU write sections: the protection key is global, so one
// section relocking it would leave another's remaining writes ignored.
var scuMu sync.Mutex

// scuUnlock enables write access to SCU registers until the matching scuLock.
func scuUnlock() {
	scuMu.Lock()
	SCU.WritePROTECTIONKEY(0x1688A8A8)
}

// scuLock re-enables SCU write protection.
func scuLock() {
	SCU.WritePROTECTIONKEY(0x1)
	scuMu.Unlock()
}

// EnableUART5Clock ensures the UART5 clock is running.
// SCU0C bit 15 = UART5 clock stop; writing 0 to it enables the clock.
func EnableUART5Clock() {
	scuUnlock()
	// Clear bit 15 (UART5 clock stop) in SCU0C.
	v := SCU.ReadCLKSTOP1()
	v &^= 1 << 15
	SCU.WriteCLKSTOP1(v)
	scuLock()
}

// Ethernet MAC controller bases (AST2500 datasheet, chapter 16).
const (
	MAC1_BASE = 0x1e660000
	MAC2_BASE = 0x1e680000
)

// SCU04 reset and SCU0C clock stop bits of the two MACs (AST2500 datasheet
// SCU04: bit 11 "Reset MAC#1", bit 12 "Reset MAC#2"; SCU0C: bit 20 "Stop
// MAC#1 Clock", bit 21 "Stop MAC#2 Clock").
const (
	sysRstMAC1  = 1 << 11
	sysRstMAC2  = 1 << 12
	clkStopMAC1 = 1 << 20
	clkStopMAC2 = 1 << 21

	macResetHold = 100 * time.Microsecond
	macClockWait = 10 * time.Millisecond
)

// ErrBadMAC is returned for a MAC index other than 1 or 2.
var ErrBadMAC = errors.New("ast2500: no such MAC")

func macBits(index int) (reset, clkStop uint32, err error) {
	switch index {
	case 1:
		return sysRstMAC1, clkStopMAC1, nil
	case 2:
		return sysRstMAC2, clkStopMAC2, nil
	}
	return 0, 0, ErrBadMAC
}

// EnableMAC takes Ethernet MAC index (1 or 2) out of reset with its clock
// running, following the datasheet's clock and reset sequence (SCU0C note):
// assert the reset, wait 100 us, start the clock, wait 10 ms, release the
// reset. A loader may leave the MAC in reset with its clock stopped, which is
// the state this sequence starts from.
//
// It sleeps, so it must not run before the scheduler does. The RGMII clock
// delays (SCU48) can only change while the MAC is in reset and are the
// loader's to set.
func EnableMAC(index int) error {
	reset, clkStop, err := macBits(index)
	if err != nil {
		return err
	}

	scuUnlock()
	defer scuLock()

	SCU.WriteSYSRSTCTRL1(SCU.ReadSYSRSTCTRL1() | reset)
	time.Sleep(macResetHold)
	SCU.WriteCLKSTOP1(SCU.ReadCLKSTOP1() &^ clkStop)
	time.Sleep(macClockWait)
	SCU.WriteSYSRSTCTRL1(SCU.ReadSYSRSTCTRL1() &^ reset)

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

	SCU.WriteSYSRSTCTRL1(SCU.ReadSYSRSTCTRL1() | reset)
	SCU.WriteCLKSTOP1(SCU.ReadCLKSTOP1() | clkStop)

	return nil
}

// MACEnabled reports whether Ethernet MAC index (1 or 2) is out of reset with
// its clock running.
func MACEnabled(index int) (bool, error) {
	reset, clkStop, err := macBits(index)
	if err != nil {
		return false, err
	}

	return SCU.ReadSYSRSTCTRL1()&reset == 0 && SCU.ReadCLKSTOP1()&clkStop == 0, nil
}
