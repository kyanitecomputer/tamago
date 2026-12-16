// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

package rng

import (
	"math/rand/v2"
	"testing"
)

func good() func() uint32 {
	r := rand.New(rand.NewPCG(1, 2))
	return func() uint32 { return r.Uint32() }
}

func TestStartup(t *testing.T) {
	counter := uint32(0)
	odd := good()

	tests := []struct {
		name   string
		sample func() uint32
		ok     bool
	}{
		{"random", good(), true},
		{"stuck", func() uint32 { return 0x5a5a5a5a }, false},
		{"counter", func() uint32 { counter += 0x10000; return counter }, false},
		{"stuck bit", func() uint32 { return odd() | 1 }, false},
	}

	for _, tt := range tests {
		var h Health

		if err := h.Startup(tt.sample); (err == nil) != tt.ok {
			t.Errorf("%s: unexpected result %v", tt.name, err)
		}
	}
}

func TestRepetition(t *testing.T) {
	var h Health

	for i := 0; i < rctCutoff-1; i++ {
		if err := h.Check(7); err != nil {
			t.Fatalf("failed after %d samples: %v", i+1, err)
		}
	}

	if err := h.Check(7); err == nil {
		t.Error("repetition not detected")
	}
}

// feed returns the first error after samples, of which every period-th, from
// the first, is the value 1 and the others are random.
func feed(samples, period int) error {
	var h Health
	r := good()

	for i := 0; i < samples; i++ {
		s := r()
		if i%period == 0 {
			s = 1
		}

		if err := h.Check(s); err != nil {
			return err
		}
	}

	return nil
}

func TestProportion(t *testing.T) {
	// 25% of the samples are equal
	if err := feed(4*aptWindow, 4); err != nil {
		t.Errorf("unbiased source rejected: %v", err)
	}

	// 50% of the samples are equal
	if err := feed(aptWindow, 2); err == nil {
		t.Error("biased source not detected")
	}
}

func TestConditioner(t *testing.T) {
	c := &Conditioner{Sample: good()}

	if err := c.Init(); err != nil {
		t.Fatal(err)
	}

	a, b := make([]byte, 100), make([]byte, 100)
	c.GetRandomData(a)
	c.GetRandomData(b)

	if string(a) == string(b) || string(a[:32]) == string(a[32:64]) {
		t.Error("repeated output")
	}
}

func TestConditionerFailure(t *testing.T) {
	n := 0
	r := good()

	c := &Conditioner{Sample: func() uint32 {
		if n++; n > startupSamples+3*samplesPerBlock {
			return 1
		}

		return r()
	}}

	if err := c.Init(); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if recover() != ErrHealth || c.Err() != ErrHealth {
			t.Error("no panic on a failed health test")
		}
	}()

	c.GetRandomData(make([]byte, 32*4))
	t.Error("output of a failed source")
}

func TestConditionerStartupFailure(t *testing.T) {
	c := &Conditioner{Sample: func() uint32 { return 0 }}

	if c.Init() == nil {
		t.Fatal("stuck source accepted")
	}

	defer func() {
		if recover() == nil {
			t.Error("output of a failed source")
		}
	}()

	c.GetRandomData(make([]byte, 1))
}
