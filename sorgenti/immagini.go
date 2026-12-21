package main

// Le schermate del riepilogo: animate nell'app, ferme nelle immagini.

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// scena è una schermata animata. Dopo durata secondi è ferma, e l'immagine da
// condividere è quell'ultimo fotogramma.
type scena struct {
	nome    string
	fondo   color.RGBA
	durata  float64
	disegna func(t tela, s float64)
}

var serie = []struct {
	nome    string
	prepara func(Riepilogo) scena
}{
	{"copertina", copertina}, {"foto", quante}, {"obiettivo", conCosa}, {"focale", aCheFocale},
	{"mese", quando}, {"buio", alBuio}, {"profilo", chiSei},
}

// prepara crea le scene, scegliendo le foto. Con quali, per esempio "4" o
// "1,4", prepara soltanto quelle.
func prepara(r Riepilogo, quali string) ([]scena, error) {
	richieste := map[int]bool{}
	for _, s := range strings.FieldsFunc(quali, func(c rune) bool { return c == ',' || c == ' ' }) {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > len(serie) {
			return nil, fmt.Errorf("%q non è un numero da 1 a %d", s, len(serie))
		}
		richieste[n] = true
	}
	var scene []scena
	for i, s := range serie {
		if len(richieste) > 0 && !richieste[i+1] {
			continue
		}
		sc := s.prepara(r)
		if sc.disegna == nil {
			continue // dati mancanti
		}
		sc.nome = fmt.Sprintf("%d-%s.png", i+1, s.nome)
		scene = append(scene, sc)
	}
	if len(scene) == 0 {
		return nil, errors.New("mancano i dati per disegnarle")
	}
	return scene, nil
}

// salva scrive l'ultimo fotogramma di ogni scena nella cartella dove.
func salva(scene []scena, dove string) error {
	if err := os.MkdirAll(dove, 0o755); err != nil {
		return err
	}
	t := nuovaTela()
	for _, sc := range scene {
		sc.fotogramma(t, sc.durata)
		if err := t.scriviPNG(filepath.Join(dove, sc.nome)); err != nil {
			return err
		}
	}
	return nil
}

func (sc scena) fotogramma(t tela, s float64) {
	t.rett(0, 0, telaL, telaA, sc.fondo)
	sc.disegna(t, math.Min(s, sc.durata))
}

func (t tela) scriviPNG(percorso string) error {
	f, err := os.Create(percorso)
	if err != nil {
		return err
	}
	if err := png.Encode(f, t); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// salvaImmagini fa tutto in una volta, per il terminale.
func salvaImmagini(r Riepilogo, dove, quali string) (salvate []string, err error) {
	scene, err := prepara(r, quali)
	if err != nil {
		return nil, err
	}
	for _, sc := range scene {
		salvate = append(salvate, sc.nome)
	}
	return salvate, salva(scene, dove)
}

// conFoto compone una foto a caso in alto e i blocchi sotto.
func conFoto(fondo color.RGBA, foto []Foto, alto, sotto int, blocchi []blocco) scena {
	_, img := pesca(foto, telaL, alto, 50)
	if img == nil {
		return scena{fondo: fondo, durata: durata(blocchi), disegna: func(t tela, s float64) {
			t.impila(0, telaA, s, blocchi)
		}}
	}
	const prima = 0.5 // la foto comincia prima del testo
	return scena{fondo: fondo, durata: prima + durata(blocchi), disegna: func(t tela, s float64) {
		t.otturatore(img, 0, 0, tratto(s, 0, 0.8))
		t.impila(alto, telaA-sotto, s-prima, blocchi)
	}}
}

// mescola restituisce le foto in ordine casuale, senza toccare la lista.
func mescola(foto []Foto) []Foto {
	m := append([]Foto(nil), foto...)
	rand.Shuffle(len(m), func(i, j int) { m[i], m[j] = m[j], m[i] })
	return m
}

func filtra(foto []Foto, prova func(Foto) bool) (scelte []Foto) {
	for _, f := range foto {
		if prova(f) {
			scelte = append(scelte, f)
		}
	}
	return
}

const bruciata = 230 // oltre questa luminosità media una foto è quasi bianca

// pesca prende una foto a caso, purché leggibile e né troppo scura né bruciata.
func pesca(foto []Foto, largo, alto, minimo int) (Foto, *image.RGBA) {
	m := mescola(foto)
	for _, f := range m[:min(len(m), 40)] {
		if img, err := anteprima(f.Percorso, largo, alto); err == nil && luce(img) >= minimo && luce(img) <= bruciata {
			return f, img
		}
	}
	return Foto{}, nil
}

// provini sceglie n foto a caso, una per giornata, poi ricomincia; mai due
// dello stesso quarto d'ora.
func provini(foto []Foto, n, largo, alto int) (immagini []*image.RGBA) {
	var giorni [][]Foto
	for i, f := range foto {
		if i == 0 || f.Quando.Format("0102") != foto[i-1].Quando.Format("0102") {
			giorni = append(giorni, nil)
		}
		giorni[len(giorni)-1] = append(giorni[len(giorni)-1], f)
	}
	for i := range giorni {
		giorni[i] = mescola(giorni[i])
	}
	type provino struct {
		quando time.Time
		img    *image.RGBA
	}
	var presi []provino
	for ancora := true; ancora && len(presi) < n; {
		ancora = false
		rand.Shuffle(len(giorni), func(i, j int) { giorni[i], giorni[j] = giorni[j], giorni[i] })
		for i := range giorni {
			for len(giorni[i]) > 0 && len(presi) < n {
				f := giorni[i][0]
				giorni[i] = giorni[i][1:]
				vicina := false
				for _, p := range presi {
					vicina = vicina || f.Quando.Sub(p.quando).Abs() < 15*time.Minute
				}
				if vicina {
					continue
				}
				img, err := anteprima(f.Percorso, largo, alto)
				if err != nil || luce(img) < 40 || luce(img) > bruciata {
					continue
				}
				presi = append(presi, provino{f.Quando, img})
				ancora = true
				break
			}
		}
	}
	sort.Slice(presi, func(i, j int) bool { return presi[i].quando.Before(presi[j].quando) })
	for _, p := range presi {
		immagini = append(immagini, p.img)
	}
	return
}

// copertina: un provino a contatto con le foto dell'anno e il titolo in mezzo.
func copertina(r Riepilogo) scena {
	const colonne, largo, alto, file = 3, telaL / 3, 240, 3
	const n = colonne * file * 2
	foto := provini(r.foto, n, largo, alto)
	blocchi := []blocco{
		testo(medio, 52, bianco, "Picture"), aria(44),
		pixel("WRAPPED", 60, rgbNeon), aria(52),
		titolone(110, bianco, r.titolo),
	}
	const ritmo = 0.09 // uno scatto dopo l'altro
	return scena{fondo: nero, durata: math.Max(durata(blocchi), n*ritmo+0.4), disegna: func(t tela, s float64) {
		for i, img := range foto {
			y := i / colonne * alto
			if i >= n/2 {
				y += telaA - 2*file*alto
			}
			t.otturatore(img, i%colonne*largo, y, tratto(s, float64(i)*ritmo, 0.4))
		}
		t.impila(file*alto, telaA-file*alto, s, blocchi)
	}}
}

func quante(r Riepilogo) scena {
	blocchi := []blocco{
		testo(grasso, 84, nero, "Hai premuto il pulsante di scatto"), aria(110),
		pixelConta(len(r.foto), "", 80, rgbNero), aria(110),
		testo(grasso, 84, nero, "volte"), aria(56),
		testo(medio, 56, nero, "in "+plurale(len(r.giornate), "giorno", "giorni diversi")),
	}
	return scena{fondo: giallo, durata: durata(blocchi), disegna: func(t tela, s float64) {
		t.impila(0, telaA, s, blocchi)
	}}
}

func conCosa(r Riepilogo) scena {
	blocchi := []blocco{
		testo(medio, 56, nero, "Non ti sei mai separato da"), aria(52),
		testo(grasso, 104, nero, r.lenti[0].nome), aria(86),
	}
	for i, v := range prime(r.lenti, 4) {
		parte := float64(v.n) / float64(r.lenti[0].n)
		if i > 0 {
			blocchi = append(blocchi, aria(46))
		}
		blocchi = append(blocchi,
			testo(medio, 42, nero, fmt.Sprintf("%s  ·  %.0f%%", v.nome, 100*float64(v.n)/float64(len(r.foto)))), aria(22),
			blocco{36, 0.8, func(t tela, y int, p float64) {
				l := int(math.Max(12, parte*utile) * frena(p))
				t.rett((telaL-l)/2, y, l, 36, nero)
			}})
	}
	return conFoto(azzurro, filtra(r.foto, func(f Foto) bool { return f.Lente == r.lenti[0].nome }), 720, 60, blocchi)
}

func aCheFocale(r Riepilogo) scena {
	if len(r.focali) == 0 {
		return scena{}
	}
	preferita, _ := strconv.Atoi(r.focali[0].nome)
	blocchi := []blocco{
		testo(medio, 60, bianco, "La tua focale preferita"), aria(70),
		pixelConta(preferita, "mm", 52, rgbBosco), aria(76),
		testo(grasso, 60, bianco, fmt.Sprintf("%s su %d", plurale(r.focali[0].n, "scena", "scene"), len(r.scene))),
	}
	var altre []string
	for _, v := range prime(r.focali[1:], 3) {
		altre = append(altre, v.nome+"mm")
	}
	if len(altre) > 0 {
		blocchi = append(blocchi, aria(44), testo(medio, 48, verde, "Poi "+strings.Join(altre, ", ")))
	}
	return conFoto(nero, filtra(r.foto, func(f Foto) bool {
		return int(math.Round(f.Focale)) == preferita
	}), 860, 80, blocchi)
}

func quando(r Riepilogo) scena {
	const alto = 250
	grafico := blocco{alto + 60, 1.4, func(t tela, y int, p float64) {
		const passo = utile / 12
		for i, m := range r.perMese {
			q := frena(tratto(p, float64(i)*0.045, 0.5)) // un mese dopo l'altro
			a := int(q * math.Max(8, float64(alto*m.n/r.perMese[r.mese].n)))
			c := esa(0xb35f00)
			if i == r.mese {
				c = nero
			}
			x := bordoTela + (utile-passo*12)/2 + i*passo
			t.rett(x+6, y+alto-a, passo-12, a, c)
			t.scrivi(grasso, 38, x+passo/2, y+alto+54, velata(nero, q), m.nome[:1])
		}
	}}
	giorno := fmt.Sprintf("%s %d %s", giorni[r.pieno.Weekday()], r.pieno.Day(), strings.ToLower(mesiInteri[r.pieno.Month()-1]))
	quel := r.pieno.Format("20060102")
	return conFoto(arancio, filtra(r.foto, func(f Foto) bool { return f.Quando.Format("20060102") == quel }), 660, 60, []blocco{
		testo(medio, 52, nero, "La tua giornata record"), aria(40),
		testo(grasso, 84, nero, giorno), aria(40),
		testo(medio, 52, nero, plurale(r.giornate[0].n, "foto", "foto")), aria(110),
		testo(medio, 52, nero, "Il mese in cui hai scattato di più"), aria(44),
		titolone(150, nero, mesiInteri[r.mese]), aria(64),
		grafico,
	})
}

// alBuio usa come sfondo la foto a ISO più alto, che si schiarisce mentre il
// numero sale.
func alBuio(r Riepilogo) scena {
	f := massima(r.foto, iso)
	if f.ISO <= 0 {
		return scena{}
	}
	// La foto del record; se più d'una ha lo stesso ISO, una a caso.
	record := filtra(r.foto, func(g Foto) bool { return g.ISO == f.ISO })
	g, img := pesca(record, telaL, telaA, 0)
	if img != nil {
		f = g
		// Un velo che scurisce verso il basso, per leggere il testo.
		for y := 0; y < telaA; y++ {
			k := 0.18 + 0.74*math.Min(1, math.Max(0, float64(y-telaA*2/5)/(telaA*3/10)))
			riga := img.Pix[y*img.Stride : (y+1)*img.Stride]
			for i := range riga {
				if i%4 != 3 {
					riga[i] = uint8(float64(riga[i])*(1-k) + 20*k)
				}
			}
		}
	}
	const sale = 2.2
	blocchi := []blocco{
		testo(medio, 60, bianco, "Al buio sei arrivato a"), aria(56),
		conta(230, magenta, sale, func(p float64) string {
			if p < 1 {
				return fmt.Sprintf("ISO %.0f", 100*math.Round(f.ISO*p/100))
			}
			return fmt.Sprintf("ISO %.0f", f.ISO)
		}), aria(56),
		testo(medio, 52, bianco, data(f.Quando)),
	}
	return scena{fondo: nero, durata: durata(blocchi), disegna: func(t tela, s float64) {
		if img != nil {
			t.schiarisci(img, 0.05+0.95*frena(tratto(s, attesa, sale)))
		}
		t.impila(telaA*6/10, telaA-140, s, blocchi)
	}}
}

// schiarisci copia la foto a tutta tela con la luminosità ridotta a k.
func (t tela) schiarisci(img *image.RGBA, k float64) {
	if k >= 1 {
		copy(t.Pix, img.Pix)
		return
	}
	m := uint32(k * 256)
	for i, v := range img.Pix {
		if i%4 == 3 {
			t.Pix[i] = 255
		} else {
			t.Pix[i] = uint8(uint32(v) * m >> 8)
		}
	}
}

func chiSei(r Riepilogo) scena {
	blocchi := []blocco{
		testo(medio, 64, nero, "Il tuo profilo è"), aria(90),
		titolone(260, nero, r.profilo), aria(90),
		testo(medio, 64, nero, r.perche), aria(260),
		pixel("WRAPPED", 14, rgbNero), aria(32),
		testo(grasso, 48, nero, r.titolo),
	}
	return scena{fondo: magenta, durata: durata(blocchi), disegna: func(t tela, s float64) {
		t.impila(0, telaA, s, blocchi)
	}}
}
