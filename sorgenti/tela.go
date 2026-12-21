package main

// La tela 1080x1920 e i pezzi con cui si compongono le schermate.

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strings"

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
	rgbNeon    = tinte(0xffafff, 0xff87ff, 0xff5fff, 0xff00ff, 0xd700ff)
	rgbBosco   = tinte(0xd7ff5f, 0xafff5f, 0x87ff5f, 0x5fff5f, 0x00ff87)
	rgbNero    = tinte(0x1c1c1e, 0x1c1c1e, 0x1c1c1e, 0x1c1c1e, 0x1c1c1e)
	nero       = esa(0x1c1c1e)
	bianco     = esa(0xffffff)
	giallo     = esa(0xffd700)
	arancio    = esa(0xff8700)
	azzurro    = esa(0x00d7ff)
	verde      = esa(0x5fff5f)
	magenta    = esa(0xff5fff)
	grigioTela = esa(0xa8a8ad)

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

type chiaveFaccia struct {
	font  *opentype.Font
	corpo float64
}

// tela è l'immagine su cui si disegna, con i caratteri già pronti. Ognuna va
// usata da una goroutine sola.
type tela struct {
	*image.RGBA
	facce map[chiaveFaccia]font.Face
}

var medio, grasso = carattere(ttfMedio), carattere(ttfNero)

func carattere(ttf []byte) *opentype.Font {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(err) // il font è dentro al programma: non dipende da chi lo usa
	}
	return f
}

func nuovaTela() tela {
	return tela{image.NewRGBA(image.Rect(0, 0, telaL, telaA)), map[chiaveFaccia]font.Face{}}
}

func (t tela) rett(x, y, l, a int, c color.Color) {
	draw.Draw(t.RGBA, image.Rect(x, y, x+l, y+a), image.NewUniform(c), image.Point{}, draw.Src)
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
	k := chiaveFaccia{f, corpo}
	if t.facce[k] == nil {
		t.facce[k] = faccia(f, corpo)
	}
	d := font.Drawer{Dst: t.RGBA, Src: image.NewUniform(c), Face: t.facce[k]}
	d.Dot = fixed.P(x-d.MeasureString(s).Ceil()/2, y)
	d.DrawString(s)
}

// entraIn restituisce il corpo più grande, fino a massimo, con cui il testo sta
// nella larghezza utile.
func entraIn(f *opentype.Font, massimo float64, s string) float64 {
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

// --- composizione: blocchi impilati e centrati, che entrano uno dopo l'altro ---

type blocco struct {
	alto  int
	dura  float64 // secondi dell'entrata; 0 per gli spazi vuoti
	entra func(t tela, y int, p float64)
}

const maiuscola = 0.7 // altezza di una maiuscola rispetto al corpo

func aria(n int) blocco { return blocco{alto: n} }

// tratto porta s da 0 a 1 fra inizio e inizio+dura.
func tratto(s, inizio, dura float64) float64 {
	return math.Min(1, math.Max(0, (s-inizio)/dura))
}

// frena parte veloce e rallenta alla fine.
func frena(p float64) float64 { return 1 - math.Pow(1-p, 3) }

// velata rende il colore trasparente quanto manca all'entrata completa.
func velata(c color.RGBA, p float64) color.Color {
	return color.NRGBA{c.R, c.G, c.B, uint8(255 * p)}
}

func testo(f *opentype.Font, corpo float64, c color.RGBA, s string) blocco {
	righe := aCapoTela(f, corpo, s)
	passo := int(corpo * 1.14)
	cima := int(corpo * maiuscola)
	return blocco{cima + passo*(len(righe)-1), 0.6, func(t tela, y int, p float64) {
		y += int(40 * (1 - frena(p))) // sale mentre compare
		for i, r := range righe {
			t.scrivi(f, corpo, telaL/2, y+cima+i*passo, velata(c, p), r)
		}
	}}
}

// titolone mette il testo su una riga sola, più grande che si può.
func titolone(massimo float64, c color.RGBA, s string) blocco {
	return conta(massimo, c, 0.6, func(float64) string { return s })
}

// conta è un titolone che cambia mentre entra, per esempio un numero che sale.
func conta(massimo float64, c color.RGBA, dura float64, s func(p float64) string) blocco {
	corpo := entraIn(grasso, massimo, s(1))
	cima := int(corpo * maiuscola)
	return blocco{cima, dura, func(t tela, y int, p float64) {
		t.scrivi(grasso, corpo, telaL/2, y+cima, velata(c, math.Min(1, p*3)), s(frena(p)))
	}}
}

// pixel usa le lettere a blocchi del terminale, larghe quanto la tela permette,
// e le scopre da sinistra a destra.
func pixel(s string, massimo int, sfuma []color.RGBA) blocco {
	celle := celleDi(s)
	lato := min(massimo, utile/celle)
	return blocco{5 * lato, 0.8, func(t tela, y int, p float64) {
		t.lettere(s, (telaL-celle*lato)/2, y, lato, sfuma, int(math.Ceil(p*float64(celle))))
	}}
}

// pixelConta fa salire un numero gigante da zero a n, come nel terminale.
func pixelConta(n int, suffisso string, massimo int, sfuma []color.RGBA) blocco {
	finale := fmt.Sprint(n) + suffisso
	celle := celleDi(finale)
	lato := min(massimo, utile/celle)
	return blocco{5 * lato, 1.6, func(t tela, y int, p float64) {
		s := fmt.Sprintf("%0*d", len(fmt.Sprint(n)), int(math.Round(float64(n)*frena(p)))) + suffisso
		t.lettere(s, (telaL-celle*lato)/2, y, lato, sfuma, celle)
	}}
}

func celleDi(s string) int {
	n := -1
	for _, r := range s {
		n += len(font5[r][0]) + 1
	}
	return n
}

func (t tela) lettere(s string, x, y, lato int, sfuma []color.RGBA, visibili int) {
	fine := x + visibili*lato
	for _, r := range s {
		for i, riga := range font5[r] {
			for j, c := range riga {
				if c == '#' && x+j*lato < fine {
					t.rett(x+j*lato, y+i*lato, lato, lato, sfuma[i])
				}
			}
		}
		x += (len(font5[r][0]) + 1) * lato
	}
}

const (
	attesa    = 0.2 // secondi prima del primo blocco
	accavalla = 0.45
)

// impila disegna i blocchi centrati fra da e a, come sono dopo s secondi.
func (t tela) impila(da, a int, s float64, blocchi []blocco) {
	alto := 0
	for _, b := range blocchi {
		alto += b.alto
	}
	y, inizio := da+(a-da-alto)/2, attesa
	for _, b := range blocchi {
		if b.dura > 0 {
			if p := tratto(s, inizio, b.dura); p > 0 {
				b.entra(t, y, p)
			}
			inizio += b.dura * accavalla
		}
		y += b.alto
	}
}

// durata dice quando tutti i blocchi sono al loro posto.
func durata(blocchi []blocco) float64 {
	inizio, fine := attesa, 0.0
	for _, b := range blocchi {
		fine = math.Max(fine, inizio+b.dura)
		inizio += b.dura * accavalla
	}
	return fine
}

// otturatore scopre la foto dal centro verso l'alto e il basso.
func (t tela) otturatore(img *image.RGBA, x, y int, p float64) {
	b := img.Bounds()
	a := int(float64(b.Dy()) * frena(p))
	da := (b.Dy() - a) / 2
	draw.Draw(t.RGBA, image.Rect(x, y+da, x+b.Dx(), y+da+a), img, image.Pt(0, da), draw.Src)
}
