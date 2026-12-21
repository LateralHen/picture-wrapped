//go:build !app

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const aiuto = `Picture Wrapped: il riassunto del tuo anno fotografico.

Uso: picture-wrapped [opzioni] [anno] [cartella]

  picture-wrapped                       anno corrente, cartella immagini
  picture-wrapped 2025 ~/Foto           anno e cartella a scelta
  picture-wrapped -tutto                tutte le foto, di ogni anno
  picture-wrapped -solo X-T5,X100V      solo queste macchine

Opzioni:
  -tutto     non filtra per anno
  -solo X,Y  conta solo i modelli che contengono X o Y
  -veloce    niente animazioni
  -immagini  crea solo le immagini, senza le schermate nel terminale
  -rifai 4   rifà solo l'immagine 4 con un'altra foto; anche più d'una: 1,4

Alla fine salva il riepilogo anche come immagini da condividere (1080x1920),
nella cartella da cui lo lanci. Le foto sono scelte a caso ogni volta.

Conta RAW e JPG, sottocartelle comprese; un JPG che ha già il suo RAW conta
una volta sola. Legge soltanto, non modifica nulla.
`

func main() {
	tutto := flag.Bool("tutto", false, "")
	veloce := flag.Bool("veloce", false, "")
	immagini := flag.Bool("immagini", false, "")
	rifai := flag.String("rifai", "", "")
	solo := flag.String("solo", "", "")
	flag.Usage = func() { fmt.Print(aiuto) }
	flag.Parse()

	if s, err := os.Stdout.Stat(); err == nil {
		tty = s.Mode()&os.ModeCharDevice != 0 && preparaTerminale()
	}
	animato = tty && !*veloce
	fine := make(chan os.Signal, 1)
	signal.Notify(fine, os.Interrupt)
	go func() { <-fine; ripristina(); fmt.Println(); os.Exit(130) }()

	anno, annoScelto, cartella := 0, false, ""
	for _, a := range flag.Args() {
		if n, err := strconv.Atoi(a); err == nil && len(a) == 4 {
			anno, annoScelto = n, true
		} else {
			cartella = a
		}
	}
	if cartella == "" {
		cartella = cartellaPredefinita()
	}
	if s, err := os.Stat(cartella); err != nil || !s.IsDir() {
		errore("Cartella non trovata: " + cartella)
	}

	foto, saltati := carica(cartella, *solo, func(letti, totale int) {
		if tty && (letti%25 == 0 || letti == totale) {
			fmt.Printf("\r%sSviluppo il rullino… %d/%d", margine, letti, totale)
		}
	})
	if tty {
		fmt.Println()
	}
	if saltati > 0 {
		fmt.Fprintf(os.Stderr, "%s%d file saltati (EXIF assenti o illeggibili)\n", margine, saltati)
		pausa(1500)
	}
	if len(foto) == 0 {
		errore("Nessuna foto con dati EXIF in " + cartella)
	}
	titolo := "di sempre"
	if !*tutto {
		if !annoScelto {
			anno = annoGiusto(foto)
		}
		if foto = dellAnno(foto, anno); len(foto) == 0 {
			errore(fmt.Sprintf("Nessuna foto del %d in %s", anno, cartella))
		}
		titolo = strconv.Itoa(anno)
	}
	riepilogo := riassumi(foto, titolo)
	soloImmagini := *immagini || *rifai != ""
	if !tty && !soloImmagini { // rediretto in un file: solo il testo
		mostra(riepilogo)
		return
	}
	// Le immagini si preparano mentre scorrono le schermate.
	dove := "picture-wrapped-" + strings.ReplaceAll(titolo, " ", "-")
	var salvate []string
	var err error
	pronte := make(chan bool)
	go func() {
		salvate, err = salvaImmagini(riepilogo, dove, *rifai)
		close(pronte)
	}()
	if !soloImmagini {
		mostra(riepilogo)
		ripristina()
		fmt.Println()
	}
	<-pronte
	if err != nil {
		errore("Immagini non salvate: " + err.Error())
	}
	if assoluto, e := filepath.Abs(dove); e == nil {
		dove = assoluto
	}
	riga(plurale(len(salvate), "immagine salvata", "immagini salvate") + " in " + dove)
	if *rifai != "" {
		dove = filepath.Join(dove, salvate[0]) // si guarda subito quella rifatta
	} else {
		riga("Per cambiare la foto di una sola: aggiungi -rifai e il suo numero")
	}
	if tty {
		apri(dove)
	}
}

func errore(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	if tty && runtime.GOOS == "windows" { // aperto col doppio clic
		avanti("Invio per chiudere", nil)
	}
	os.Exit(1)
}
