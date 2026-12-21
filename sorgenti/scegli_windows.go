//go:build app

package main

import (
	"os/exec"
	"strings"
	"syscall"
)

// scegliCartella apre la finestra di sistema. Restituisce "" se si annulla.
func scegliCartella(string) (string, error) {
	c := exec.Command("powershell", "-NoProfile", "-STA", "-Command", `
Add-Type -AssemblyName System.Windows.Forms
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$d = New-Object System.Windows.Forms.FolderBrowserDialog
$d.Description = 'Scegli la cartella delle foto'
$f = New-Object System.Windows.Forms.Form -Property @{TopMost = $true}
if ($d.ShowDialog($f) -eq 'OK') { [Console]::Write($d.SelectedPath) }`)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := c.Output()
	return strings.TrimSpace(string(out)), err
}
