// ASPEED AST2500 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2500

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/reg"
	"github.com/usbarmory/tamago/internal/rng"
)

// SCU random number generator registers.
const (
	SCU_RNG_CTRL = SCU_BASE + 0x74
	// bit 0 disables the generator, bits 3:1 select one of eight
	// undocumented generation methods, left at their reset value
	RNG_CTRL_DISABLE = 0

	// the 32-bit output changes every microsecond
	SCU_RNG_DATA = SCU_BASE + 0x78
)

// rngSampleNs is the time between two samples: the generator output changes
// every microsecond, two periods make sure that it did.
const rngSampleNs = 2000

var (
	rngSource = &rng.Conditioner{Sample: sampleRNG}
	rngLast   int64
	rngReady  bool
)

// RNGError returns the failure of the startup health test of the random number
// generator, nil if it passed. Before the test runs, in [Init], the runtime
// only gets unchecked samples to seed its hash functions.
func RNGError() error {
	return rngSource.Err()
}

// SampleRNG returns an unchecked sample of the random number generator, for
// its analysis.
func SampleRNG() uint32 {
	return sampleRNG()
}

//go:linkname initRNG runtime/goos.InitRNG
func initRNG() {
	// the runtime calls InitRNG before each use
	if rng.GetRandomDataFn != nil {
		return
	}

	initTimers()

	scuUnlock()
	reg.Clear(SCU_RNG_CTRL, RNG_CTRL_DISABLE)
	scuLock()

	rng.GetRandomDataFn = getRandomData
}

// startRNG runs the startup health tests, from which on [getRandomData] only
// returns conditioned data, or panics if the tests failed.
func startRNG() {
	rngSource.Init()
	rngReady = true
}

// getRandomData implements runtime/goos.GetRandomData, and with it
// crypto/rand. The SCU generator is a noise source of unknown quality, its
// samples are checked by health tests (see rng.Health) and hashed (see
// rng.Conditioner). When a test fails, either at startup or while running,
// getRandomData panics rather than return weak random data.
func getRandomData(b []byte) {
	if !rngReady {
		for read := 0; read < len(b); {
			read = rng.Fill(b, read, sampleRNG())
		}

		return
	}

	rngSource.GetRandomData(b)
}

func sampleRNG() uint32 {
	for nanotime()-rngLast < rngSampleNs {
	}

	rngLast = nanotime()

	return reg.Read(SCU_RNG_DATA)
}
