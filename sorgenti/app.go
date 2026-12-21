//go:build app

package main

// L'app con la finestra: le schermate animate, una dopo l'altra come le
// storie. Tutto è disegnato sulla tela 1080x1920, bottoni compresi, e adattato
// alla finestra.

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

//go:embed icona.png
var pngIcona []byte

type bottone struct {
	zona   image.Rectangle // sulla tela
	azione func()
}

// lavoro è quello che la preparazione consegna alla finestra quando ha finito.
type lavoro struct {
	scene []scena
	dove  string
	err   error
}

type app struct {
	tela     tela
	schermo  *ebiten.Image
	adesso   scena
	dal      time.Time
	ferma    bool // l'ultimo fotogramma è già sulla tela
	bottoni  []bottone
	cartella string
	largo    int // finestra, in pixel
	alto     int

	storie  []scena
	dove    string
	i       int // schermata corrente, da 0; len(storie) è quella finale
	mostra  bool
	pronto  chan lavoro
	scelta  chan string
	letti   atomic.Int64
	totale  atomic.Int64
	disegni atomic.Bool // foto lette, si preparano le immagini
}

func main() {
	a := &app{tela: nuovaTela(), schermo: ebiten.NewImage(telaL, telaA), scelta: make(chan string, 1)}
	a.cartella = ultimaCartella()
	if len(os.Args) > 1 {
		a.cartella = os.Args[1]
	}
	a.inizio()

	if icona, err := png.Decode(bytes.NewReader(pngIcona)); err == nil {
		ebiten.SetWindowIcon([]image.Image{icona})
	}
	ebiten.SetWindowTitle("Picture Wrapped")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	_, alto := ebiten.Monitor().Size()
	alto = min(960, alto*85/100)
	ebiten.SetWindowSize(alto*telaL/telaA, alto)
	ebiten.SetWindowSizeLimits(270, 480, -1, -1)
	err := ebiten.RunGameWithOptions(a, &ebiten.RunGameOptions{
		X11ClassName: "picture-wrapped", X11InstanceName: "picture-wrapped"})
	if err != nil {
		log.Fatal(err)
	}
}

// --- schermate fuori dal riepilogo ---

func (a *app) apriScena(sc scena) {
	a.adesso, a.dal, a.ferma, a.bottoni = sc, time.Now(), false, nil
}

func fissa(fondo color.RGBA, blocchi ...blocco) scena {
	return scena{fondo: fondo, durata: durata(blocchi), disegna: func(t tela, s float64) {
		t.impila(0, telaA, s, blocchi)
	}}
}

// rigaSola rimpicciolisce il testo finché sta su una riga.
func rigaSola(massimo float64, c color.RGBA, s string) blocco {
	return testo(medio, entraIn(medio, massimo, s)-0.5, c, strings.ReplaceAll(s, " ", "\u00a0"))
}

func (a *app) tasto(s string, fondo, scritta color.RGBA, azione func()) blocco {
	const corpo, alto = 60, 150
	l := larghezza(grasso, corpo, s) + 140
	return blocco{alto, 0.5, func(t tela, y int, p float64) {
		zona := image.Rect((telaL-l)/2, y, (telaL+l)/2, y+alto)
		t.rett(zona.Min.X, y, l, alto, velata(fondo, p))
		t.scrivi(grasso, corpo, telaL/2, y+alto/2+21, velata(scritta, p), s)
		if p >= 1 {
			a.bottoni = append(a.bottoni, bottone{zona, azione})
		}
	}}
}

func (a *app) inizio() {
	a.mostra = false
	a.apriScena(fissa(nero,
		testo(medio, 60, bianco, "Picture"), aria(50),
		pixel("WRAPPED", 60, rgbNeon), aria(200),
		testo(medio, 46, grigioTela, "Le tue foto sono in"), aria(40),
		rigaSola(56, bianco, corta(a.cartella)), aria(120),
		a.tasto("Inizia", giallo, nero, a.comincia), aria(50),
		a.tasto("Cambia cartella", esa(0x3a3a3e), bianco, a.chiediCartella),
	))
}

func (a *app) chiediCartella() {
	go func() {
		c, err := scegliCartella(a.cartella)
		if err != nil {
			log.Print(err)
		}
		a.scelta <- c
	}()
}

func (a *app) guasto(titolo, perche string) {
	a.mostra = false
	a.apriScena(fissa(nero,
		testo(grasso, 84, bianco, titolo), aria(80),
		testo(medio, 48, bianco, perche), aria(140),
		a.tasto("Cambia cartella", giallo, nero, a.chiediCartella),
	))
}

func (a *app) comincia() {
	a.letti.Store(0)
	a.totale.Store(0)
	a.disegni.Store(false)
	a.pronto = make(chan lavoro, 1)
	go func(cartella string, pronto chan lavoro) {
		scene, dove, err := a.prepara(cartella)
		pronto <- lavoro{scene, dove, err}
	}(a.cartella, a.pronto)

	a.apriScena(scena{fondo: nero, durata: math.Inf(1), disegna: func(t tela, s float64) {
		letti, totale := a.letti.Load(), max(1, a.totale.Load())
		scritta := "Sviluppo il rullino"
		if a.disegni.Load() {
			scritta = "Scelgo le foto"
		}
		t.scrivi(grasso, 76, telaL/2, 860, bianco, scritta)
		t.rett(bordoTela, 940, utile, 40, esa(0x3a3a3e))
		t.rett(bordoTela, 940, int(utile*letti/totale), 40, magenta)
		if a.totale.Load() > 0 {
			t.scrivi(medio, 48, telaL/2, 1060, grigioTela, fmt.Sprintf("%d di %d", letti, totale))
		}
	}})
}

// prepara legge le foto, sceglie quelle da mostrare e salva le immagini. Gira
// fuori dalla finestra, che intanto mostra a che punto è.
func (a *app) prepara(cartella string) ([]scena, string, error) {
	if s, err := os.Stat(cartella); err != nil || !s.IsDir() {
		return nil, "", fmt.Errorf("La cartella %s non c'è", corta(cartella))
	}
	foto, _ := carica(cartella, "", func(letti, totale int) {
		a.letti.Store(int64(letti))
		a.totale.Store(int64(totale))
	})
	if len(foto) == 0 {
		return nil, "", fmt.Errorf("In %s non ho trovato foto con i dati di scatto", corta(cartella))
	}
	a.disegni.Store(true)
	anno := annoGiusto(foto)
	titolo := strconv.Itoa(anno)
	scene, err := prepara(riassumi(dellAnno(foto, anno), titolo), "")
	if err != nil {
		return nil, "", err
	}
	dove := filepath.Join(cartellaImmagini(), "picture-wrapped-"+titolo)
	if err := salva(scene, dove); err != nil {
		return nil, "", fmt.Errorf("Non riesco a salvare le immagini: %w", err)
	}
	ricordaCartella(cartella)
	return scene, dove, nil
}

func (a *app) vai(i int) {
	if i < 0 {
		return
	}
	a.i = min(i, len(a.storie))
	if a.i < len(a.storie) {
		a.apriScena(a.storie[a.i])
		return
	}
	a.apriScena(fissa(nero,
		pixel("WRAPPED", 60, rgbNeon), aria(150),
		testo(grasso, 84, bianco, fmt.Sprintf("Le tue %d immagini sono pronte", len(a.storie))), aria(110),
		testo(medio, 46, grigioTela, "Le trovi in"), aria(40),
		rigaSola(56, bianco, corta(a.dove)), aria(130),
		a.tasto("Apri la cartella", giallo, nero, func() { apri(a.dove) }), aria(50),
		a.tasto("Rivedi", esa(0x3a3a3e), bianco, func() { a.vai(0) }),
	))
}

// --- finestra ---

func (a *app) Update() error {
	select {
	case l := <-a.pronto:
		a.pronto = nil
		if l.err != nil {
			a.guasto("Qualcosa non va", l.err.Error())
			break
		}
		a.storie, a.dove, a.mostra = l.scene, l.dove, true
		a.vai(0)
	case c := <-a.scelta:
		if c != "" && a.pronto == nil {
			a.cartella = c
			a.inizio()
		}
	default:
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyF) || inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		ebiten.SetFullscreen(false)
	}

	sopra := false
	x, y, su := a.puntatore()
	for _, b := range a.bottoni {
		sopra = sopra || su && image.Pt(x, y).In(b.zona)
	}
	if sopra {
		ebiten.SetCursorShape(ebiten.CursorShapePointer)
	} else {
		ebiten.SetCursorShape(ebiten.CursorShapeDefault)
	}

	premuto := inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter)
	clic := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	for _, b := range a.bottoni {
		if clic && image.Pt(x, y).In(b.zona) || premuto { // Invio è il primo bottone
			b.azione()
			return nil
		}
	}
	if !a.mostra {
		return nil
	}
	finale := a.i == len(a.storie)
	cx, _ := ebiten.CursorPosition()
	sinistra := cx < a.largo*3/10 // come nelle storie: a sinistra si torna indietro
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft), inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
		clic && sinistra && !finale:
		a.vai(a.i - 1)
	case !finale && (clic || premuto || inpututil.IsKeyJustPressed(ebiten.KeyArrowRight) ||
		inpututil.IsKeyJustPressed(ebiten.KeySpace)):
		a.vai(a.i + 1)
	}
	return nil
}

// posaTela dice come la tela sta nella finestra: ingrandimento e angolo.
func posaTela(largo, alto int) (k, x, y float64) {
	k = math.Min(float64(largo)/telaL, float64(alto)/telaA)
	return k, (float64(largo) - telaL*k) / 2, (float64(alto) - telaA*k) / 2
}

func (a *app) puntatore() (x, y int, su bool) {
	cx, cy := ebiten.CursorPosition()
	k, ox, oy := posaTela(a.largo, a.alto)
	x, y = int((float64(cx)-ox)/k), int((float64(cy)-oy)/k)
	return x, y, image.Pt(x, y).In(image.Rect(0, 0, telaL, telaA))
}

func (a *app) Draw(dst *ebiten.Image) {
	if s := time.Since(a.dal).Seconds(); !a.ferma {
		a.bottoni = nil // si registrano di nuovo mentre si disegnano
		a.adesso.fotogramma(a.tela, s)
		a.schermo.WritePixels(a.tela.Pix)
		a.ferma = s >= a.adesso.durata
	}
	dst.Fill(a.adesso.fondo)
	b := dst.Bounds()
	k, x, y := posaTela(b.Dx(), b.Dy())
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x, y)
	dst.DrawImage(a.schermo, op)
	if a.mostra {
		a.segmenti(dst, k, x, y)
	}
}

// segmenti disegna in alto a che punto si è, come nelle storie.
func (a *app) segmenti(dst *ebiten.Image, k, x, y float64) {
	const spazio = 10
	n := len(a.storie)
	l := (utile - spazio*float64(n-1)) / float64(n)
	for i := 0; i < n; i++ {
		c := color.NRGBA{255, 255, 255, 110}
		if i <= a.i {
			c.A = 255
		}
		sx := x + k*(bordoTela+float64(i)*(l+spazio))
		// Un'ombra sottile li tiene visibili su qualsiasi foto o colore.
		vector.FillRect(dst, float32(sx-k*2), float32(y+k*26), float32(k*(l+4)), float32(k*14), color.NRGBA{0, 0, 0, 90}, false)
		vector.FillRect(dst, float32(sx), float32(y+k*28), float32(k*l), float32(k*10), c, false)
	}
}

func (a *app) Layout(largo, alto int) (int, int) {
	k := ebiten.Monitor().DeviceScaleFactor()
	a.largo, a.alto = int(float64(largo)*k), int(float64(alto)*k)
	return a.largo, a.alto
}

// --- cartelle ---

// corta scrive la cartella personale come ~.
func corta(p string) string {
	if casa, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, casa+string(filepath.Separator)) {
		return "~" + p[len(casa):]
	}
	return p
}

func cartellaImmagini() string {
	casa, _ := os.UserHomeDir()
	for _, c := range []string{"Pictures", "Immagini"} {
		p := filepath.Join(casa, c)
		if s, err := os.Stat(p); err == nil && s.IsDir() {
			return p
		}
	}
	return casa
}

func fileRicordo() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "picture-wrapped", "cartella.txt")
}

func ultimaCartella() string {
	if b, err := os.ReadFile(fileRicordo()); err == nil {
		c := strings.TrimSpace(string(b))
		if s, err := os.Stat(c); err == nil && s.IsDir() {
			return c
		}
	}
	return cartellaPredefinita()
}

// ricordaCartella è una comodità: se non riesce, la prossima volta si sceglie.
func ricordaCartella(c string) {
	p := fileRicordo()
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		_ = os.WriteFile(p, []byte(c+"\n"), 0o644)
	}
}
