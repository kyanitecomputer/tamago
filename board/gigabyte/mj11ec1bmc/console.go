// Gigabyte MJ11-EC1 BMC support for tamago/arm
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkprintk

package mj11ec1bmc

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/aspeed/ast2500"
)

// tee receives the runtime console output as well, see [SetConsoleTee].
var tee func(byte)

// SetConsoleTee makes f receive every byte that the runtime writes to the
// console, before it goes to UART5: its own output, the panic message and
// traceback of a crash among it, and whatever the application writes to
// os.Stdout and os.Stderr. An application that wants the crash output alone
// writes its own logs to the UART instead.
//
// The runtime calls f while it is crashing, from any goroutine and the system
// stack, so f must neither allocate nor block. The function has to be set once,
// before the output it should see, and not be changed afterwards.
func SetConsoleTee(f func(byte)) {
	tee = f
}

// printk routes runtime console output to UART5, the BMC debug console,
// with a carriage return before each line feed.
//
//go:linkname printk runtime/goos.Printk
func printk(c byte) {
	if f := tee; f != nil {
		f(c)
	}

	if c == '\n' {
		ast2500.UART5.Tx('\r')
	}

	ast2500.UART5.Tx(c)
}
