// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package rng

import (
	"crypto/sha256"
	"encoding/binary"
	"sync"
)

// samplesPerBlock is the number of noise samples hashed in a block of random
// data. At least 2 bits of min-entropy per sample, see [Health], give 320 bits
// of entropy for 256 bits of output, which the hash function can condense
// (NIST SP 800-90B, 3.1.5.1).
const samplesPerBlock = 160

// Conditioner turns a noise source of unknown quality into random data. Each
// block of output is the SHA-256 hash of 640 bytes of samples, which are
// checked by the [Health] tests.
//
// After a failed health test the conditioner does not generate data anymore:
// [Conditioner.GetRandomData] panics.
type Conditioner struct {
	sync.Mutex

	// Sample returns a sample of the noise source.
	Sample func() uint32

	health Health
	err    error
}

// Init runs the startup health tests on the noise source.
func (c *Conditioner) Init() error {
	c.Lock()
	defer c.Unlock()

	c.err = c.health.Startup(c.Sample)

	return c.err
}

// Err returns the health test failure, if any.
func (c *Conditioner) Err() error {
	c.Lock()
	defer c.Unlock()

	return c.err
}

// GetRandomData returns len(b) random bytes, it panics when a health test of
// the noise source fails.
func (c *Conditioner) GetRandomData(b []byte) {
	c.Lock()
	defer c.Unlock()

	for len(b) > 0 {
		block := c.block()
		b = b[copy(b, block[:]):]
	}
}

func (c *Conditioner) block() [sha256.Size]byte {
	var samples [4 * samplesPerBlock]byte

	for i := 0; i < len(samples) && c.err == nil; i += 4 {
		s := c.Sample()
		c.err = c.health.Check(s)
		binary.LittleEndian.PutUint32(samples[i:], s)
	}

	if c.err != nil {
		panic(c.err)
	}

	return sha256.Sum256(samples[:])
}
