package main

// Tutto ciò che riguarda l'aspetto: colori, numeri giganti, barre, animazioni.

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

const margine = "    "

var (
	tty       bool // stiamo scrivendo su un terminale vero
	animato   bool
	disegnata [2]int // dimensioni del terminale all'ultima schermata
	tasti     = bufio.NewReader(os.Stdin)
)

// Sfumature a 256 colori, una tinta per ogni riga delle cifre giganti.
var (
	alba   = []int{226, 220, 214, 208, 202}
	mare   = []int{123, 87, 51, 45, 39}
	neon   = []int{219, 213, 207, 201, 165}
	bosco  = []int{191, 155, 119, 83, 48}
	grigio = 245
)

func colora(c int, s string) string {
	if !tty {
		return s
	}
	return fmt.Sprintf("\033[38;5;%dm%s\033[0m", c, s)
}

func forte(c int, s string) string {
	if !tty {
		return s
	}
	return fmt.Sprintf("\033[1;38;5;%dm%s\033[0m", c, s)
}

// misura restituisce le dimensioni del terminale, o 80x24 se non si sanno.
func misura() (colonne, righe int) {
	if tty {
		colonne, righe = grandezza()
	}
	if colonne <= 0 || righe <= 0 {
		return 80, 24
	}
	return
}

func riga(parti ...string) { fmt.Println(margine + strings.Join(parti, "")) }

func pausa(ms int) {
	if animato {
		time.Sleep(time.Duration(ms) * time.Millisecond)
	}
}

var font5 = map[rune][5]string{
	'0': {"###", "# #", "# #", "# #", "###"},
	'1': {"## ", " # ", " # ", " # ", "###"},
	'2': {"###", "  #", "###", "#  ", "###"},
	'3': {"###", "  #", "###", "  #", "###"},
	'4': {"# #", "# #", "###", "  #", "  #"},
	'5': {"###", "#  ", "###", "  #", "###"},
	'6': {"###", "#  ", "###", "# #", "###"},
	'7': {"###", "  #", "  #", "  #", "  #"},
	'8': {"###", "# #", "###", "# #", "###"},
	'9': {"###", "# #", "###", "  #", "###"},
	'm': {"     ", "     ", "#####", "# # #", "# # #"},
	'W': {"#   #", "#   #", "# # #", "## ##", "#   #"},
	'R': {"## ", "# #", "## ", "# #", "# #"},
	'A': {"###", "# #", "###", "# #", "# #"},
	'P': {"###", "# #", "###", "#  ", "#  "},
	'E': {"###", "#  ", "## ", "#  ", "###"},
	'D': {"## ", "# #", "# #", "# #", "## "},
	' ': {" ", " ", " ", " ", " "},
}

// ingrandimento sceglie quanto fare grandi le cifre: riempiono lo spazio
// libero, lasciando posto ad altre righe di testo. 0 è la versione stretta.
func ingrandimento(testo string, colonne, righe int) int {
	celle := 0
	for _, r := range testo {
		celle += len(font5[r][0]) + 1
	}
	if celle*2 > colonne {
		return 0
	}
	return max(1, min(4, colonne/(celle*2), righe/5))
}

// lettere disegna il testo a caratteri giganti; ogni riga del font ne occupa
// max(1, k) sullo schermo.
func lettere(testo string, k int) (righe []string) {
	largo := max(1, 2*k)
	for i := 0; i < 5; i++ {
		var b strings.Builder
		for _, r := range testo {
			for _, c := range font5[r][i] + " " {
				if c == '#' {
					b.WriteString(strings.Repeat("█", largo))
				} else {
					b.WriteString(strings.Repeat(" ", largo))
				}
			}
		}
		for j := 0; j < max(1, k); j++ {
			righe = append(righe, b.String())
		}
	}
	return
}

func gigante(testo string, tinte []int, k int) {
	for i, l := range lettere(testo, k) {
		riga(colora(tinte[i/max(1, k)], l))
	}
}

// contaTerminale fa salire un numero gigante da zero al valore finale; altre è il
// numero di righe da lasciare libere per il resto della schermata.
func contaTerminale(n int, suffisso string, tinte []int, altre int) {
	largo := len(fmt.Sprint(n))
	colonne, righe := misura()
	k := ingrandimento(fmt.Sprint(n)+suffisso, colonne-2*len(margine), righe-altre)
	alte := 5 * max(1, k)
	if animato && alte < righe {
		for i := 0; i < 24; i++ {
			t := 1 - math.Pow(1-float64(i)/24, 3)
			gigante(fmt.Sprintf("%0*d", largo, int(float64(n)*t))+suffisso, tinte, k)
			pausa(35)
			fmt.Printf("\033[%dA", alte)
		}
	}
	gigante(fmt.Sprint(n)+suffisso, tinte, k)
}

type voce struct {
	nome string
	n    int
}

func barre(originali []voce, tinta int) {
	voci := append([]voce(nil), originali...) // i nomi si accorciano solo qui
	colonne, righe := misura()
	const numeri = 14 // spazi e numeri attorno alla barra
	libere := colonne - 2*len(margine) - numeri
	nomi := max(8, libere*3/5)
	totale, massimo, col := 0, 1, 0
	for i := range voci {
		if r := []rune(voci[i].nome); len(r) > nomi {
			voci[i].nome = string(r[:nomi-1]) + "…"
		}
		totale += voci[i].n
		massimo = max(massimo, voci[i].n)
		col = max(col, utf8.RuneCountInString(voci[i].nome))
	}
	if totale == 0 {
		riga("nessun dato")
		return
	}
	largo := max(4, libere-col)
	passi := 1
	if animato && len(voci) < righe {
		passi = 16
	}
	for p := 1; p <= passi; p++ {
		t := 1 - math.Pow(1-float64(p)/float64(passi), 3)
		for _, v := range voci {
			piene := int(math.Round(float64(largo) * t * float64(v.n) / float64(massimo)))
			if v.n > 0 && piene == 0 {
				piene = 1
			}
			c := tinta
			if v.n < massimo {
				c = grigio
			}
			riga(fmt.Sprintf("%-*s  ", col, v.nome),
				colora(c, strings.Repeat("█", piene)), strings.Repeat(" ", largo-piene),
				fmt.Sprintf(" %5d  %3.0f%%", v.n, 100*float64(v.n)/float64(totale)))
		}
		if p < passi {
			pausa(30)
			fmt.Printf("\033[%dA", len(voci))
		}
	}
}

func schermata() {
	disegnata[0], disegnata[1] = misura()
	if tty {
		fmt.Print("\033[2J\033[3J\033[H\033[?25l")
	}
	fmt.Print("\n\n")
}

func ripristina() {
	if tty {
		fmt.Print("\033[0m\033[?25h")
	}
}

// avanti aspetta Invio; restituisce false se si vuole uscire. Se nel frattempo
// il terminale cambia dimensioni, ridisegna la schermata.
func avanti(invito string, ridisegna func()) bool {
	fmt.Println()
	if !tty {
		return true
	}
	fmt.Print(margine + colora(grigio, invito))
	risposta := make(chan bool, 1)
	go func() {
		s, err := tasti.ReadString('\n')
		risposta <- err == nil && !strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "q")
	}()
	orologio := time.NewTicker(150 * time.Millisecond)
	defer orologio.Stop()
	for {
		select {
		case r := <-risposta:
			return r
		case <-orologio.C:
			if c, r := misura(); ridisegna != nil && (c != disegnata[0] || r != disegnata[1]) {
				ridisegna()
				fmt.Print("\n" + margine + colora(grigio, invito))
			}
		}
	}
}

// aCapo spezza il testo fra le parole in righe di al massimo largo caratteri.
func aCapo(s string, largo int) (righe []string) {
	corrente := ""
	for _, p := range strings.Fields(s) {
		for utf8.RuneCountInString(p) > largo { // parola più lunga della riga
			if corrente != "" {
				righe, corrente = append(righe, corrente), ""
			}
			r := []rune(p)
			righe, p = append(righe, string(r[:largo])), string(r[largo:])
		}
		if corrente != "" && utf8.RuneCountInString(corrente+" "+p) > largo {
			righe, corrente = append(righe, corrente), ""
		}
		corrente = strings.TrimSpace(corrente + " " + p)
	}
	return append(righe, corrente)
}

// card riempie il terminale con il riquadro finale.
func card(titolo string, dati [][2]string) {
	type linea struct {
		testo string
		tinta func(string) string
	}
	const etichetta = 12
	liscio := func(s string) string { return s }
	colonne, righe := misura()
	largo := max(etichetta+12, colonne-2*len(margine)-2)
	alto := righe - 6 // bordi, margine sopra e invito sotto
	interno := largo - 4

	var corpo []linea
	voci := 0
	for _, d := range dati {
		for i, t := range aCapo(d[1], interno-etichetta) {
			nome := ""
			if i == 0 {
				nome = d[0]
				voci++
			}
			corpo = append(corpo, linea{fmt.Sprintf("%-*s%s", etichetta, nome, t), liscio})
		}
	}
	testa := []linea{}
	for _, t := range aCapo(titolo, interno) {
		testa = append(testa, linea{t, func(s string) string { return forte(220, s) }})
	}
	testa = append(testa, linea{"", liscio})
	// Se avanza spazio: prima la scritta gigante, poi l'aria fra le righe.
	if k := ingrandimento("WRAPPED", interno, alto-len(corpo)-len(testa)-3); k > 0 &&
		alto >= len(corpo)+len(testa)+5*k+3 {
		var g []linea
		for i, t := range lettere("WRAPPED", k) {
			c := neon[i/k]
			g = append(g, linea{strings.TrimSuffix(t, strings.Repeat(" ", 2*k)), func(s string) string { return colora(c, s) }})
		}
		testa = append(append(g, linea{"", liscio}), testa...)
	}
	if alto >= len(testa)+len(corpo)+voci+2 {
		var arioso []linea
		for i, l := range corpo {
			if i > 0 && !strings.HasPrefix(l.testo, " ") {
				arioso = append(arioso, linea{"", liscio})
			}
			arioso = append(arioso, l)
		}
		corpo = arioso
	}

	// Titolo e dati sono due blocchi, ciascuno centrato.
	bordo := func(s string) string { return colora(213, s) }
	stampa := func(l linea, prima int) {
		dopo := max(0, largo-prima-utf8.RuneCountInString(l.testo))
		riga(bordo("│"), strings.Repeat(" ", prima), l.tinta(l.testo), strings.Repeat(" ", dopo), bordo("│"))
		pausa(40)
	}
	vuote := max(0, alto-len(testa)-len(corpo))
	if !tty {
		vuote = 2
	}
	riga(bordo("╭" + strings.Repeat("─", largo) + "╮"))
	for i := 0; i < vuote/2; i++ {
		stampa(linea{"", liscio}, 0)
	}
	for _, l := range testa {
		stampa(l, max(0, (largo-utf8.RuneCountInString(l.testo))/2))
	}
	massimo := 0
	for _, l := range corpo {
		massimo = max(massimo, utf8.RuneCountInString(l.testo))
	}
	for _, l := range corpo {
		stampa(l, max(0, (largo-massimo)/2))
	}
	for i := 0; i < vuote-vuote/2; i++ {
		stampa(linea{"", liscio}, 0)
	}
	riga(bordo("╰" + strings.Repeat("─", largo) + "╯"))
}
