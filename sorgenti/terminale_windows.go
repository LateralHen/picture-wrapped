package main

import (
	"syscall"
	"unsafe"
)

// Le console classiche di Windows vanno avvisate che useremo i colori ANSI.
func preparaTerminale() bool {
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return false
	}
	var modo uint32
	if syscall.GetConsoleMode(h, &modo) != nil {
		return false
	}
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("SetConsoleMode").
		Call(uintptr(h), uintptr(modo|0x0004))
	return ok != 0
}

// grandezza chiede alla console quante colonne e righe ha adesso.
func grandezza() (colonne, righe int) {
	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return 0, 0
	}
	var d struct {
		larghezza, altezza, x, y    int16
		attributi                   uint16
		sinistra, alto, destra, giu int16
		maxX, maxY                  int16
	}
	ok, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleScreenBufferInfo").
		Call(uintptr(h), uintptr(unsafe.Pointer(&d)))
	if ok == 0 {
		return 0, 0
	}
	return int(d.destra-d.sinistra) + 1, int(d.giu-d.alto) + 1
}
