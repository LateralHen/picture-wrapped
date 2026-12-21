package main

// Le anteprime JPEG che le macchine salvano dentro ai RAW.

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/jpeg"
	"io"
	"os"

	"golang.org/x/image/draw"
)

// anteprima restituisce la foto già dritta, ridotta in modo da coprire
// largo x alto pixel e ritagliata al centro.
func anteprima(percorso string, largo, alto int) (*image.RGBA, error) {
	f, err := os.Open(percorso)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	tag := map[uint16]valore{}
	if err := leggiTag(f, tag); err != nil {
		return nil, err
	}
	da, quanto, err := trovaJPEG(f, info.Size(), tag)
	if err != nil {
		return nil, err
	}
	img, err := jpeg.Decode(io.NewSectionReader(f, da, quanto))
	if err != nil {
		return nil, err
	}
	return riempi(raddrizza(img, int(tag[tagVerso].numero)), largo, alto), nil
}

// trovaJPEG dice dove comincia l'anteprima nel file e quanto è lunga.
func trovaJPEG(r io.ReaderAt, lungo int64, tag map[uint16]valore) (da, quanto int64, err error) {
	testa, err := leggi(r, 0, 88)
	if err != nil {
		return 0, 0, err
	}
	switch {
	case string(testa[4:8]) == "ftyp": // CR3: un box uuid che contiene PRVW
		err = errFormato
		cercaBox(r, 0, lungo, func(tipo string, inizio, fine int64) bool {
			if tipo != "uuid" {
				return true
			}
			b, e := leggi(r, inizio, 64)
			if e != nil || !bytes.Contains(b, []byte("PRVW")) {
				return true
			}
			if i := bytes.Index(b, []byte{0xFF, 0xD8, 0xFF}); i >= 0 {
				da, quanto, err = inizio+int64(i), fine-inizio-int64(i), nil
			}
			return false
		})
		return
	case testa[0] == 0xFF && testa[1] == 0xD8:
		return 0, lungo, nil
	case string(testa[:8]) == "FUJIFILM":
		da = int64(binary.BigEndian.Uint32(testa[84:]))
		return da, lungo - da, nil
	}
	da, quanto = int64(tag[tagStrisce].numero), int64(tag[tagLunghezza].numero)
	b, err := leggi(r, da, 2)
	if err != nil || b[0] != 0xFF || b[1] != 0xD8 {
		return 0, 0, errFormato
	}
	return da, quanto, nil
}

// raddrizza applica la rotazione scritta negli EXIF.
func raddrizza(img image.Image, verso int) image.Image {
	if verso != 3 && verso != 6 && verso != 8 {
		return img
	}
	b := img.Bounds()
	l, a := b.Dx(), b.Dy()
	if verso != 3 {
		l, a = a, l
	}
	dritta := image.NewRGBA(image.Rect(0, 0, l, a))
	for y := 0; y < a; y++ {
		for x := 0; x < l; x++ {
			ox, oy := l-1-x, a-1-y // 3: capovolta
			switch verso {
			case 6:
				ox, oy = y, l-1-x
			case 8:
				ox, oy = a-1-y, x
			}
			dritta.Set(x, y, img.At(b.Min.X+ox, b.Min.Y+oy))
		}
	}
	return dritta
}

func riempi(img image.Image, largo, alto int) *image.RGBA {
	b := img.Bounds()
	l, a := b.Dx(), b.Dy()
	if l*alto > a*largo {
		l = a * largo / alto
	} else {
		a = l * alto / largo
	}
	x, y := b.Min.X+(b.Dx()-l)/2, b.Min.Y+(b.Dy()-a)/2
	r := image.NewRGBA(image.Rect(0, 0, largo, alto))
	draw.CatmullRom.Scale(r, r.Bounds(), img, image.Rect(x, y, x+l, y+a), draw.Src, nil)
	return r
}

// luce è la luminosità media, da 0 a 255.
func luce(img *image.RGBA) int {
	somma, n := 0, 0
	for i := 0; i+2 < len(img.Pix); i += 4 * 37 {
		somma += (2*int(img.Pix[i]) + 5*int(img.Pix[i+1]) + int(img.Pix[i+2])) / 8
		n++
	}
	return somma / max(1, n)
}
