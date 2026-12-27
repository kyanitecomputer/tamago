// ASPEED AST2700 DCSCM board support for tamago/arm64
// https://github.com/usbarmory/tamago
//
// Copyright (c) The TamaGo Authors. All Rights Reserved.
//
// Use of this source code is governed by the license
// that can be found in the LICENSE file.

//go:build !linkprintk

package ast2700dcscm

import (
	_ "unsafe"

	"github.com/usbarmory/tamago/soc/aspeed/ast2700"
)

// tee receives the runtime console output as well, see [SetConsoleTee].
var tee func(byte)

// SetConsoleTee makes f receive every byte that the runtime writes to the
// console, before it goes to UART12: its own output, the panic message and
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

// printk routes single-byte runtime console output to UART12.
// LSR polling ensures characters are not dropped on real hardware.
//
//go:linkname printk runtime/goos.Printk
func printk(c byte) {
	if f := tee; f != nil {
		f(c)
	}

	if c == '\n' {
		ast2700.UART12.Tx('\r')
	}
	ast2700.UART12.Tx(c)
}
