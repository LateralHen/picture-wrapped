//go:build app && !windows

package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// scegliCartella apre la finestra di sistema. Restituisce "" se si annulla.
func scegliCartella(da string) (string, error) {
	const titolo = "Scegli la cartella delle foto"
	if runtime.GOOS == "darwin" {
		out, _ := exec.Command("osascript", "-e",
			`POSIX path of (choose folder with prompt "`+titolo+`")`).Output()
		return strings.TrimRight(strings.TrimSpace(string(out)), "/"), nil
	}
	for _, c := range [][]string{
		{"zenity", "--file-selection", "--directory", "--title=" + titolo, "--filename=" + da + string(filepath.Separator)},
		{"kdialog", "--title", titolo, "--getexistingdirectory", da},
	} {
		if _, err := exec.LookPath(c[0]); err == nil {
			out, _ := exec.Command(c[0], c[1:]...).Output()
			return strings.TrimRight(string(out), "\n"), nil
		}
	}
	return "", errors.New("serve zenity o kdialog per scegliere la cartella")
}
