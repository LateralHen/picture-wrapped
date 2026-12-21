//go:build !windows

package main

import (
	"os"
	"syscall"
	"unsafe"
)

func preparaTerminale() bool { return true }

// grandezza chiede al terminale quante colonne e righe ha adesso.
func grandezza() (colonne, righe int) {
	var d struct{ righe, colonne, x, y uint16 }
	syscall.Syscall(syscall.SYS_IOCTL, os.Stdout.Fd(),
		uintptr(syscall.TIOCGWINSZ), uintptr(unsafe.Pointer(&d)))
	return int(d.colonne), int(d.righe)
}
