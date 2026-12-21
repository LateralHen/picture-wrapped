package main

// Il riepilogo come serie di immagini verticali 1080x1920, da condividere.

import (
	_ "embed"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed caratteri/bricolage-500.ttf
var ttfMedio []byte

//go:embed caratteri/bricolage-800.ttf
var ttfNero []byte

const (
	telaL, telaA = 1080, 1920
	bordoTela    = 64
	utile        = telaL - 2*bordoTela
)

var (
	rgbNeon  = tinte(0xffafff, 0xff87ff, 0xff5fff, 0xff00ff, 0xd700ff)
	rgbBosco = tinte(0xd7ff5f, 0xafff5f, 0x87ff5f, 0x5fff5f, 0x00ff87)
	rgbNero  = tinte(0x1c1c1e, 0x1c1c1e, 0x1c1c1e, 0x1c1c1e, 0x1c1c1e)
	nero     = esa(0x1c1c1e)
	bianco   = esa(0xffffff)
	giallo   = esa(0xffd700)
	arancio  = esa(0xff8700)
	azzurro  = esa(0x00d7ff)
	verde    = esa(0x5fff5f)
	magenta  = esa(0xff5fff)

	mesiInteri = strings.Fields("Gennaio Febbraio Marzo Aprile Maggio Giugno Luglio Agosto Settembre Ottobre Novembre Dicembre")
)

func tinte(v ...uint32) (t []color.RGBA) {
	for _, c := range v {
		t = append(t, esa(c))
	}
	return
}

func esa(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

type tela struct{ *image.RGBA }

var medio, grasso = carattere(ttfMedio), carattere(ttfNero)

func carattere(ttf []byte) *opentype.Font {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(err) // il font è dentro al programma: non dipende da chi lo usa
	}
	return f
}

func nuovaTela(fondo color.Color) tela {
	t := tela{image.NewRGBA(image.Rect(0, 0, telaL, telaA))}
	t.rett(0, 0, telaL, telaA, fondo)
	return t
}

func (t tela) rett(x, y, l, a int, c color.Color) {
	draw.Draw(t, image.Rect(x, y, x+l, y+a), image.NewUniform(c), image.Point{}, draw.Src)
}

func (t tela) incolla(img image.Image, x, y int) {
	draw.Draw(t, img.Bounds().Add(image.Pt(x, y)), img, image.Point{}, draw.Src)
}

func faccia(f *opentype.Font, corpo float64) font.Face {
	// Con un font valido e un corpo positivo NewFace non fallisce.
	r, _ := opentype.NewFace(f, &opentype.FaceOptions{Size: corpo, DPI: 72, Hinting: font.HintingNone})
	return r
}

func larghezza(f *opentype.Font, corpo float64, s string) int {
	return font.MeasureString(faccia(f, corpo), s).Ceil()
}

// scrivi centra il testo sull'asse x, con la linea di base in y.
func (t tela) scrivi(f *opentype.Font, corpo float64, x, y int, c color.Color, s string) {
	d := font.Drawer{Dst: t, Src: image.NewUniform(c), Face: faccia(f, corpo),
		Dot: fixed.P(x-larghezza(f, corpo, s)/2, y)}
	d.DrawString(s)
}

// entra restituisce il corpo più grande, fino a massimo, con cui il testo sta
// nella larghezza utile.
func entra(f *opentype.Font, massimo float64, s string) float64 {
	if l := larghezza(f, massimo, s); l > utile {
		return massimo * utile / float64(l)
	}
	return massimo
}

// aCapoTela spezza il testo in righe di lunghezza simile, senza lasciare una
// parola da sola in fondo.
func aCapoTela(f *opentype.Font, corpo float64, s string) []string {
	righe := spezza(f, corpo, utile, s)
	for largo := utile - 20; largo > utile/3; largo -= 20 {
		strette := spezza(f, corpo, largo, s)
		if len(strette) > len(righe) {
			break
		}
		righe = strette
	}
	return righe
}

func spezza(f *opentype.Font, corpo float64, largo int, s string) (righe []string) {
	corrente := ""
	for _, p := range strings.Fields(s) {
		prova := strings.TrimSpace(corrente + " " + p)
		if corrente != "" && larghezza(f, corpo, prova) > largo {
			righe, corrente = append(righe, corrente), p
			continue
		}
		corrente = prova
	}
	return append(righe, corrente)
}

// --- composizione: blocchi impilati e centrati ---

type blocco struct {
	alto    int
	disegna func(t tela, y int) // y è il bordo superiore
}

const maiuscola = 0.7 // altezza di una maiuscola rispetto al corpo

func aria(n int) blocco { return blocco{n, func(tela, int) {}} }

func testo(f *opentype.Font, corpo float64, c color.Color, s string) blocco {
	righe := aCapoTela(f, corpo, s)
	passo := int(corpo * 1.14)
	cima := int(corpo * maiuscola)
	return blocco{cima + passo*(len(righe)-1), func(t tela, y int) {
		for i, r := range righe {
			t.scrivi(f, corpo, telaL/2, y+cima+i*passo, c, r)
		}
	}}
}

// titolone mette il testo su una riga sola, più grande che si può.
func titolone(massimo float64, c color.Color, s string) blocco {
	corpo := entra(grasso, massimo, s)
	cima := int(corpo * maiuscola)
	return blocco{cima, func(t tela, y int) { t.scrivi(grasso, corpo, telaL/2, y+cima, c, s) }}
}

// pixel usa le lettere a blocchi del terminale, larghe quanto la tela permette.
func pixel(s string, massimo int, sfuma []color.RGBA) blocco {
	celle := -1
	for _, r := range s {
		celle += len(font5[r][0]) + 1
	}
	lato := min(massimo, utile/celle)
	return blocco{5 * lato, func(t tela, y int) {
		x := (telaL - celle*lato) / 2
		for _, r := range s {
			for i, riga := range font5[r] {
				for j, c := range riga {
					if c == '#' {
						t.rett(x+j*lato, y+i*lato, lato, lato, sfuma[i])
					}
				}
			}
			x += (len(font5[r][0]) + 1) * lato
		}
	}}
}

func (t tela) impila(da, a int, blocchi ...blocco) {
	alto := 0
	for _, b := range blocchi {
		alto += b.alto
	}
	y := da + (a-da-alto)/2
	for _, b := range blocchi {
		b.disegna(t, y)
		y += b.alto
	}
}

// --- le immagini ---

var serie = []struct {
	nome    string
	disegna func(Riepilogo) tela
}{
	{"copertina", copertina}, {"foto", quante}, {"obiettivo", conCosa}, {"focale", aCheFocale},
	{"mese", quando}, {"buio", alBuio}, {"profilo", chiSei},
}

// salvaImmagini crea la serie nella cartella dove. Con quali, per esempio
// "4" o "1,4", rifà soltanto quelle.
func salvaImmagini(r Riepilogo, dove, quali string) (salvate []string, err error) {
	richieste := map[int]bool{}
	for _, s := range strings.FieldsFunc(quali, func(c rune) bool { return c == ',' || c == ' ' }) {
		n, err := strconv.Atoi(s)
		if err != nil || n < 1 || n > len(serie) {
			return nil, fmt.Errorf("%q non è un numero da 1 a %d", s, len(serie))
		}
		richieste[n] = true
	}
	if err := os.MkdirAll(dove, 0o755); err != nil {
		return nil, err
	}
	for i, s := range serie {
		if len(richieste) > 0 && !richieste[i+1] {
			continue
		}
		t := s.disegna(r)
		if t.RGBA == nil {
			continue // dati mancanti
		}
		nome := fmt.Sprintf("%d-%s.png", i+1, s.nome)
		if err := t.salva(filepath.Join(dove, nome)); err != nil {
			return salvate, err
		}
		salvate = append(salvate, nome)
	}
	if len(salvate) == 0 {
		return nil, errors.New("mancano i dati per disegnarle")
	}
	return salvate, nil
}

func (t tela) salva(percorso string) error {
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

// inCima mette una foto a caso in alto e restituisce dove comincia il resto.
func (t tela) inCima(foto []Foto, alto int) int {
	_, img := pesca(foto, telaL, alto, 50)
	if img == nil {
		return 0
	}
	t.incolla(img, 0, 0)
	return alto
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
func copertina(r Riepilogo) tela {
	const colonne, largo, alto, file = 3, telaL / 3, 240, 3
	t := nuovaTela(nero)
	const n = colonne * file * 2
	for i, img := range provini(r.foto, n, largo, alto) {
		y := i / colonne * alto
		if i >= n/2 {
			y += telaA - 2*file*alto
		}
		t.incolla(img, i%colonne*largo, y)
	}
	t.impila(file*alto, telaA-file*alto,
		testo(medio, 52, bianco, "Picture"), aria(44),
		pixel("WRAPPED", 60, rgbNeon), aria(52),
		titolone(110, bianco, r.titolo))
	return t
}

func quante(r Riepilogo) tela {
	t := nuovaTela(giallo)
	t.impila(0, telaA,
		testo(grasso, 84, nero, "Hai premuto il pulsante di scatto"), aria(110),
		pixel(fmt.Sprint(len(r.foto)), 80, rgbNero), aria(110),
		testo(grasso, 84, nero, "volte"), aria(56),
		testo(medio, 56, nero, "in "+plurale(len(r.giornate), "giorno", "giorni diversi")))
	return t
}

func conCosa(r Riepilogo) tela {
	t := nuovaTela(azzurro)
	inizio := t.inCima(filtra(r.foto, func(f Foto) bool { return f.Lente == r.lenti[0].nome }), 720)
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
			blocco{36, func(t tela, y int) {
				l := max(12, int(parte*utile))
				t.rett((telaL-l)/2, y, l, 36, nero)
			}})
	}
	t.impila(inizio, telaA-60, blocchi...)
	return t
}

func aCheFocale(r Riepilogo) tela {
	if len(r.focali) == 0 {
		return tela{}
	}
	preferita, _ := strconv.Atoi(r.focali[0].nome)
	t := nuovaTela(nero)
	inizio := t.inCima(filtra(r.foto, func(f Foto) bool {
		return int(math.Round(f.Focale)) == preferita
	}), 860)
	blocchi := []blocco{
		testo(medio, 60, bianco, "La tua focale preferita"), aria(70),
		pixel(r.focali[0].nome+"mm", 52, rgbBosco), aria(76),
		testo(grasso, 60, bianco, fmt.Sprintf("%s su %d", plurale(r.focali[0].n, "scena", "scene"), len(r.scene))),
	}
	var altre []string
	for _, v := range prime(r.focali[1:], 3) {
		altre = append(altre, v.nome+"mm")
	}
	if len(altre) > 0 {
		blocchi = append(blocchi, aria(44), testo(medio, 48, verde, "Poi "+strings.Join(altre, ", ")))
	}
	t.impila(inizio, telaA-80, blocchi...)
	return t
}

func quando(r Riepilogo) tela {
	t := nuovaTela(arancio)
	record := r.pieno.Format("20060102")
	inizio := t.inCima(filtra(r.foto, func(f Foto) bool { return f.Quando.Format("20060102") == record }), 660)
	const alto = 250
	grafico := blocco{alto + 60, func(t tela, y int) {
		const passo = utile / 12
		for i, m := range r.perMese {
			a := alto * m.n / r.perMese[r.mese].n
			c := color.Color(esa(0xb35f00))
			if i == r.mese {
				c = nero
			}
			x := bordoTela + (utile-passo*12)/2 + i*passo
			a = max(a, 8)
			t.rett(x+6, y+alto-a, passo-12, a, c)
			t.scrivi(grasso, 38, x+passo/2, y+alto+54, nero, m.nome[:1])
		}
	}}
	giorno := fmt.Sprintf("%s %d %s", giorni[r.pieno.Weekday()], r.pieno.Day(), strings.ToLower(mesiInteri[r.pieno.Month()-1]))
	t.impila(inizio, telaA-60,
		testo(medio, 52, nero, "La tua giornata record"), aria(40),
		testo(grasso, 84, nero, giorno), aria(40),
		testo(medio, 52, nero, plurale(r.giornate[0].n, "foto", "foto")), aria(110),
		testo(medio, 52, nero, "Il mese in cui hai scattato di più"), aria(44),
		titolone(150, nero, mesiInteri[r.mese]), aria(64),
		grafico)
	return t
}

// alBuio usa come sfondo la foto a ISO più alto.
func alBuio(r Riepilogo) tela {
	f := massima(r.foto, iso)
	if f.ISO <= 0 {
		return tela{}
	}
	t := nuovaTela(nero)
	// La foto del record; se più d'una ha lo stesso ISO, una a caso.
	record := filtra(r.foto, func(g Foto) bool { return g.ISO == f.ISO })
	if g, img := pesca(record, telaL, telaA, 0); img != nil {
		f = g
		t.incolla(img, 0, 0)
	}
	// Un velo che scurisce verso il basso, per leggere il testo.
	for y := 0; y < telaA; y++ {
		k := 0.18 + 0.74*math.Min(1, math.Max(0, float64(y-telaA*2/5)/(telaA*3/10)))
		riga := t.Pix[y*t.Stride : (y+1)*t.Stride]
		for i := range riga {
			if i%4 != 3 {
				riga[i] = uint8(float64(riga[i])*(1-k) + 20*k)
			}
		}
	}
	t.impila(telaA*6/10, telaA-140,
		testo(medio, 60, bianco, "Al buio sei arrivato a"), aria(56),
		titolone(230, magenta, fmt.Sprintf("ISO %.0f", f.ISO)), aria(56),
		testo(medio, 52, bianco, data(f.Quando)))
	return t
}

func chiSei(r Riepilogo) tela {
	t := nuovaTela(magenta)
	t.impila(0, telaA,
		testo(medio, 64, nero, "Il tuo profilo è"), aria(90),
		titolone(260, nero, r.profilo), aria(90),
		testo(medio, 64, nero, r.perche), aria(260),
		pixel("WRAPPED", 14, rgbNero), aria(32),
		testo(grasso, 48, nero, r.titolo))
	return t
}
