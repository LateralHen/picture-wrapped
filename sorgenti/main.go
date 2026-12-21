// Picture Wrapped: il riassunto del tuo anno fotografico, nel terminale.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	mesi   = strings.Fields("Gen Feb Mar Apr Mag Giu Lug Ago Set Ott Nov Dic")
	giorni = strings.Fields("domenica lunedì martedì mercoledì giovedì venerdì sabato")
	raw    = regexp.MustCompile(`(?i)\.(cr3|cr2|nef|arw|dng|raf|orf|rw2|pef)$`)
	jpg    = regexp.MustCompile(`(?i)\.jpe?g$`)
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

	anno, annoScelto, cartella := time.Now().Year(), false, ""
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

	foto := carica(cartella, *solo)
	if len(foto) == 0 {
		errore("Nessuna foto con dati EXIF in " + cartella)
	}
	titolo := "di sempre"
	if !*tutto {
		if !annoScelto && len(dellAnno(foto, anno)) == 0 {
			anno = foto[len(foto)-1].Quando.Year() // l'ultimo anno con foto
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

// apri mostra una cartella o un'immagine; se non ci riesce, pazienza.
func apri(percorso string) {
	comando := "xdg-open"
	switch runtime.GOOS {
	case "darwin":
		comando = "open"
	case "windows":
		comando = "explorer"
	}
	_ = exec.Command(comando, percorso).Start()
}

func errore(msg string) {
	fmt.Fprintln(os.Stderr, msg)
	if tty && runtime.GOOS == "windows" { // aperto col doppio clic
		avanti("Invio per chiudere", nil)
	}
	os.Exit(1)
}

func cartellaPredefinita() string {
	casa, _ := os.UserHomeDir()
	for _, c := range []string{"Pictures/import", "Pictures", "Immagini"} {
		p := filepath.Join(casa, c)
		if s, err := os.Stat(p); err == nil && s.IsDir() {
			return p
		}
	}
	return "."
}

func dellAnno(foto []Foto, anno int) (sel []Foto) {
	for _, f := range foto {
		if f.Quando.Year() == anno {
			sel = append(sel, f)
		}
	}
	return
}

func carica(cartella, solo string) []Foto {
	var listaRaw, listaJpg []string
	filepath.WalkDir(cartella, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // cartella illeggibile: si va avanti
		}
		nome := d.Name()
		if d.IsDir() {
			if p != cartella && (strings.HasPrefix(nome, ".") ||
				strings.HasSuffix(nome, ".photoslibrary") || strings.HasSuffix(nome, ".lrdata")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(nome, ".") {
			return nil
		}
		if raw.MatchString(nome) {
			listaRaw = append(listaRaw, p)
		} else if jpg.MatchString(nome) {
			listaJpg = append(listaJpg, p)
		}
		return nil
	})
	lista := append(listaRaw, listaJpg...)

	lavori, esiti := make(chan string), make(chan *Foto)
	var gruppo sync.WaitGroup
	for i := 0; i < 8; i++ {
		gruppo.Add(1)
		go func() {
			defer gruppo.Done()
			for p := range lavori {
				f, err := leggiFoto(p)
				if err != nil {
					esiti <- nil
					continue
				}
				f.Nome = filepath.Base(p)
				esiti <- &f
			}
		}()
	}
	go func() {
		for _, p := range lista {
			lavori <- p
		}
		close(lavori)
		gruppo.Wait()
		close(esiti)
	}()

	var filtri []string
	for _, s := range strings.Split(strings.ToLower(solo), ",") {
		if s = strings.TrimSpace(s); s != "" {
			filtri = append(filtri, s)
		}
	}
	var lette []Foto
	letti, saltati := 0, 0
	for f := range esiti {
		letti++
		if tty && (letti%25 == 0 || letti == len(lista)) {
			fmt.Printf("\r%sSviluppo il rullino… %d/%d", margine, letti, len(lista))
		}
		if f == nil {
			saltati++
			continue
		}
		if ammessa(f.Macchina, filtri) {
			if f.Lente == "" {
				f.Lente = "obiettivo sconosciuto"
			}
			lette = append(lette, *f)
		}
	}
	foto := senzaDoppioni(lette)
	if tty {
		fmt.Println()
	}
	if saltati > 0 {
		fmt.Fprintf(os.Stderr, "%s%d file saltati (EXIF assenti o illeggibili)\n", margine, saltati)
		pausa(1500)
	}
	sort.Slice(foto, func(i, j int) bool {
		if !foto[i].Quando.Equal(foto[j].Quando) {
			return foto[i].Quando.Before(foto[j].Quando)
		}
		return foto[i].Nome < foto[j].Nome
	})
	return foto
}

// senzaDoppioni toglie le copie dello stesso scatto e i JPG che hanno già il
// loro RAW: quelli della macchina e quelli esportati, anche se rinominati.
func senzaDoppioni(lette []Foto) (foto []Foto) {
	type chiave struct {
		nome, macchina string
		quando         time.Time
	}
	viste := map[chiave]bool{}
	for _, vuoleRaw := range []bool{true, false} {
		for _, f := range lette {
			if raw.MatchString(f.Nome) != vuoleRaw {
				continue
			}
			nome := strings.ToLower(strings.TrimSuffix(f.Nome, filepath.Ext(f.Nome)))
			k := chiave{nome, f.Macchina, f.Quando}
			delRaw := chiave{"", f.Macchina, f.Quando}
			if viste[k] || (!vuoleRaw && viste[delRaw]) {
				continue
			}
			viste[k] = true
			if vuoleRaw {
				viste[delRaw] = true
			}
			foto = append(foto, f)
		}
	}
	return
}

func ammessa(macchina string, filtri []string) bool {
	for _, s := range filtri {
		if strings.Contains(strings.ToLower(macchina), s) {
			return true
		}
	}
	return len(filtri) == 0
}

// --- statistiche ---

// scene riduce ogni raffica (scatti a un secondo o meno) a una foto sola.
func scene(foto []Foto) (s []Foto) {
	ultima := map[string]time.Time{}
	for _, f := range foto {
		if t, ok := ultima[f.Macchina]; !ok || f.Quando.Sub(t) > time.Second {
			s = append(s, f)
		}
		ultima[f.Macchina] = f.Quando
	}
	return
}

func classifica(foto []Foto, campo func(Foto) string) []voce {
	n := map[string]int{}
	for _, f := range foto {
		if k := campo(f); k != "" {
			n[k]++
		}
	}
	var v []voce
	for k, c := range n {
		v = append(v, voce{k, c})
	}
	sort.Slice(v, func(i, j int) bool {
		if v[i].n != v[j].n {
			return v[i].n > v[j].n
		}
		return v[i].nome < v[j].nome
	})
	return v
}

type fascia struct {
	fino float64
	nome string
}

func perFascia(foto []Foto, campo func(Foto) float64, fasce []fascia) []voce {
	v := make([]voce, len(fasce))
	for i := range fasce {
		v[i].nome = fasce[i].nome
	}
	for _, f := range foto {
		x := campo(f)
		for i := range fasce {
			if x > 0 && x <= fasce[i].fino {
				v[i].n++
				break
			}
		}
	}
	return v
}

func quota(foto []Foto, prova func(Foto) bool) float64 {
	n := 0
	for _, f := range foto {
		if prova(f) {
			n++
		}
	}
	return float64(n) / float64(len(foto))
}

func massima(foto []Foto, campo func(Foto) float64) Foto {
	m := foto[0]
	for _, f := range foto {
		if campo(f) > campo(m) {
			m = f
		}
	}
	return m
}

func prime(v []voce, n int) []voce { return v[:min(n, len(v))] }

func data(t time.Time) string {
	return fmt.Sprintf("%s %d %s %d", giorni[t.Weekday()], t.Day(),
		strings.ToLower(mesi[t.Month()-1]), t.Year())
}

func posa(s float64) string {
	if s >= 0.3 {
		return fmt.Sprintf("%.3g s", s)
	}
	return fmt.Sprintf("1/%.0f s", 1/s)
}

// plurale sceglie fra singolare e plurale: "1 giorno", "3 giorni".
func plurale(n int, uno, tanti string) string {
	if n == 1 {
		return "1 " + uno
	}
	return fmt.Sprintf("%d %s", n, tanti)
}

func focale(f Foto) float64 { return f.Focale }
func iso(f Foto) float64    { return f.ISO }
func tempo(f Foto) float64  { return f.Posa }

// ritratto sceglie il profilo la cui soglia è superata di più.
func ritratto(foto, sc []Foto) (nome, perche string) {
	notte := quota(sc, func(f Foto) bool { return f.Quando.Hour() >= 20 || f.Quando.Hour() < 5 })
	tele := quota(sc, func(f Foto) bool { return f.Focale > 70 })
	largo := quota(sc, func(f Foto) bool { return f.Focale > 0 && f.Focale <= 24 })
	aperto := quota(sc, func(f Foto) bool { return f.Apertura > 0 && f.Apertura <= 2.8 })
	raffica := float64(len(foto)) / float64(len(sc))
	nome, perche = "TUTTOFARE", "Un po' di tutto, senza fissarti su niente."
	migliore := 1.0
	for _, p := range []struct {
		forza        float64
		nome, perche string
	}{
		{notte / .35, "NOTTAMBULO", fmt.Sprintf("Il %.0f%% delle scene è dopo le 20.", notte*100)},
		{tele / .35, "CECCHINO", fmt.Sprintf("Il %.0f%% delle scene è oltre i 70mm.", tele*100)},
		{largo / .55, "ESPLORATORE", fmt.Sprintf("Il %.0f%% delle scene è a 24mm o meno.", largo*100)},
		{aperto / .5, "CACCIATORE DI LUCE", fmt.Sprintf("Il %.0f%% delle scene è a f/2.8 o più aperto.", aperto*100)},
		{raffica / 2.5, "MITRAGLIA", fmt.Sprintf("In media %.1f foto per ogni scena.", raffica)},
	} {
		if p.forza >= migliore {
			migliore, nome, perche = p.forza, p.nome, p.perche
		}
	}
	return
}

// --- schermate ---

// Riepilogo raccoglie i numeri dell'anno, per il terminale e per le immagini.
type Riepilogo struct {
	titolo                                          string // "2026" o "di sempre"
	foto, scene                                     []Foto
	giornate, macchine, lenti, focali, ore, perMese []voce
	mese                                            int // il mese con più foto, da 0
	pieno                                           time.Time
	profilo, perche                                 string
}

func riassumi(foto []Foto, titolo string) Riepilogo {
	sc := scene(foto)
	r := Riepilogo{
		titolo:   titolo,
		foto:     foto,
		scene:    sc,
		giornate: classifica(foto, func(f Foto) string { return f.Quando.Format("2006-01-02") }),
		macchine: classifica(foto, func(f Foto) string { return f.Macchina }),
		lenti:    classifica(foto, func(f Foto) string { return f.Lente }),
		focali: classifica(sc, func(f Foto) string {
			if f.Focale <= 0 {
				return ""
			}
			return strconv.Itoa(int(math.Round(f.Focale)))
		}),
		ore:     classifica(foto, func(f Foto) string { return f.Quando.Format("15") }),
		perMese: make([]voce, 12),
	}
	for i := range r.perMese {
		r.perMese[i].nome = mesi[i]
	}
	for _, f := range foto {
		r.perMese[f.Quando.Month()-1].n++
	}
	for i, m := range r.perMese {
		if m.n > r.perMese[r.mese].n {
			r.mese = i
		}
	}
	r.profilo, r.perche = ritratto(foto, sc)
	r.pieno, _ = time.Parse("2006-01-02", r.giornate[0].nome)
	return r
}

func mostra(r Riepilogo) {
	foto, sc, titolo := r.foto, r.scene, r.titolo
	giornate, macchine, lenti := r.giornate, r.macchine, r.lenti
	focali, ore, perMese := r.focali, r.ore, r.perMese
	top, pieno, profilo, perche := perMese[r.mese], r.pieno, r.profilo, r.perche

	schermate := []func(){
		func() {
			colonne, righe := misura()
			gigante("WRAPPED", neon, ingrandimento("WRAPPED", colonne-2*len(margine), righe-7))
			fmt.Println()
			riga(forte(255, "Il tuo anno in fotografia: "+titolo))
		},
		func() {
			riga("Hai premuto il pulsante di scatto")
			fmt.Println()
			conta(len(foto), "", alba, 10)
			fmt.Println()
			riga("volte, in ", forte(220, plurale(len(giornate), "giorno", "giorni diversi")), ".")
			riga(colora(grigio, "Contando ogni raffica una volta: "+plurale(len(sc), "scena", "scene")+"."))
		},
		func() {
			riga("Non ti sei mai separato da")
			riga(forte(87, lenti[0].nome))
			fmt.Println()
			barre(prime(lenti, 6), 45)
			if len(macchine) > 1 {
				fmt.Println()
				riga("Montato su")
				fmt.Println()
				barre(prime(macchine, 5), 45)
			}
		},
		func() {
			if len(focali) == 0 {
				riga("Nessuna focale registrata.")
				return
			}
			riga("La tua focale preferita")
			fmt.Println()
			n, _ := strconv.Atoi(focali[0].nome)
			conta(n, "mm", bosco, 19)
			fmt.Println()
			seguono := ""
			for i, v := range focali[1:min(4, len(focali))] {
				seguono += []string{". Poi ", ", ", ", "}[i] + fmt.Sprintf("%smm (%d)", v.nome, v.n)
			}
			riga(forte(83, plurale(focali[0].n, "scena", "scene")), fmt.Sprintf(" su %d", len(sc)), seguono)
			fmt.Println()
			riga("Raggruppando le focali vicine:")
			barre(perFascia(sc, focale, []fascia{{24, "fino a 24mm"}, {35, "25-35mm"},
				{50, "36-50mm"}, {70, "51-70mm"}, {100, "71-100mm"}, {149.5, "101-149mm"},
				{1e9, "150mm e oltre"}}), 83)
			fmt.Println()
			riga(colora(grigio, fmt.Sprintf("Oltre i 70mm: %.0f%% delle scene.",
				100*quota(sc, func(f Foto) bool { return f.Focale > 70 }))))
		},
		func() {
			riga("Il tuo mese è stato ", forte(214, top.nome))
			fmt.Println()
			barre(perMese, 208)
			fmt.Println()
			riga("Ora preferita: ", forte(214, "le "+ore[0].nome))
			riga("Giornata record: ", forte(214, data(pieno)), fmt.Sprintf(", %d foto", giornate[0].n))
		},
		func() {
			riga("Quanto buio hai sfidato?")
			fmt.Println()
			barre(perFascia(sc, iso, []fascia{{400, "fino a ISO 400"}, {1600, "ISO 401-1600"},
				{6400, "ISO 1601-6400"}, {1e9, "oltre ISO 6400"}}), 207)
			fmt.Println()
			if f := massima(foto, iso); f.ISO > 0 {
				riga("ISO più alto: ", forte(213, fmt.Sprintf("%.0f", f.ISO)), colora(grigio, "  "+f.Nome+", "+data(f.Quando)))
			}
			if f := massima(foto, tempo); f.Posa > 0 {
				riga("Posa più lunga: ", forte(213, posa(f.Posa)), colora(grigio, "  "+f.Nome+", "+data(f.Quando)))
			}
		},
		func() {
			righe := [][2]string{
				{"Foto", fmt.Sprintf("%d in %s", len(foto), plurale(len(giornate), "giorno", "giorni"))},
				{"Macchina", macchine[0].nome},
				{"Obiettivo", lenti[0].nome},
			}
			if len(focali) > 0 {
				righe = append(righe, [2]string{"Focale", focali[0].nome + "mm"})
			}
			righe = append(righe, [2]string{"Mese", top.nome},
				[2]string{"Ora", "le " + ore[0].nome}, [2]string{"", ""},
				[2]string{"Profilo", profilo}, [2]string{"", perche})
			card("PICTURE WRAPPED "+strings.ToUpper(titolo), righe)
		},
	}
	for i, s := range schermate {
		schermata()
		s()
		invito := "Invio per continuare, q per uscire"
		if i == len(schermate)-1 {
			invito = "Invio per chiudere"
		}
		movimento := animato
		animato = false // al ridimensionamento si ridisegna senza animazioni
		continua := avanti(invito, func() { schermata(); s() })
		animato = movimento
		if !continua {
			return
		}
	}
}
