// ASPEED AST2600 SoC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package ast2600

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/internal/rng"
	"github.com/usbarmory/tamago/soc/aspeed/trng"
)

// TRNG is the random number generator with a data valid flag (RNG 2).
var TRNG = &trng.TRNG{Base: SCU_BASE + 0x530}

var (
	rngSource = &rng.Conditioner{Sample: sampleRNG}
	rngReady  bool
)

// RNGError returns the failure of the health tests of the random number
// generator, nil if they passed. Before they first run, in [Init], the runtime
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
	EnableHACEClock()

	scuUnlock()
	TRNG.Init()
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
// crypto/rand. When a health test of the generator fails, either at startup or
// while running, it panics rather than return weak random data.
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
	return TRNG.Sample()
}
