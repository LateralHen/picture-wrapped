package main

// Lettore EXIF minimale: solo libreria standard, solo i campi che servono.
// Formati: CR3 (contenitore ISO), JPG, RAF (JPG incorporato) e tutti i RAW
// basati su TIFF (CR2, NEF, ARW, DNG, PEF, ORF, RW2).

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"strings"
	"time"
)

const (
	tagModello   = 0x0110
	tagStrisce   = 0x0111
	tagVerso     = 0x0112
	tagLunghezza = 0x0117
	tagExifIFD   = 0x8769
	tagPosa      = 0x829A
	tagApertura  = 0x829D
	tagISO       = 0x8827
	tagISOEsteso = 0x8832
	tagData      = 0x9003
	tagFocale    = 0x920A
	tagLente     = 0xA434
)

var errFormato = errors.New("formato non riconosciuto")

type valore struct {
	testo  string
	numero float64
}

type Foto struct {
	Nome, Macchina, Lente       string
	Percorso                    string
	Quando                      time.Time
	Focale, Apertura, ISO, Posa float64
}

func leggiFoto(percorso string) (Foto, error) {
	var foto Foto
	f, err := os.Open(percorso)
	if err != nil {
		return foto, err
	}
	defer f.Close()

	tag := map[uint16]valore{}
	if err := leggiTag(f, tag); err != nil {
		return foto, err
	}
	quando, err := time.Parse("2006:01:02 15:04:05", tag[tagData].testo)
	if err != nil {
		return foto, err
	}
	foto = Foto{
		Percorso: percorso,
		Macchina: strings.TrimPrefix(tag[tagModello].testo, "Canon "),
		Lente:    tag[tagLente].testo,
		Quando:   quando,
		Focale:   tag[tagFocale].numero,
		Apertura: tag[tagApertura].numero,
		ISO:      tag[tagISO].numero,
		Posa:     tag[tagPosa].numero,
	}
	// Oltre 65535 il campo ISO classico si satura: vale quello esteso.
	if foto.ISO >= 65535 && tag[tagISOEsteso].numero > foto.ISO {
		foto.ISO = tag[tagISOEsteso].numero
	}
	return foto, nil
}

func leggiTag(r io.ReaderAt, tag map[uint16]valore) error {
	testa, err := leggi(r, 0, 88)
	if err != nil {
		return err
	}
	switch {
	case string(testa[4:8]) == "ftyp":
		return leggiCR3(r, tag)
	case testa[0] == 0xFF && testa[1] == 0xD8:
		return leggiJPEG(r, 0, tag)
	case string(testa[:8]) == "FUJIFILM":
		return leggiJPEG(r, int64(binary.BigEndian.Uint32(testa[84:])), tag)
	default:
		return leggiTIFF(r, 0, tag)
	}
}

func leggi(r io.ReaderAt, pos int64, n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(io.NewSectionReader(r, pos, int64(n)), b)
	return b, err
}

// cercaBox chiama trovato per ogni box ISO compreso fra inizio e fine.
func cercaBox(r io.ReaderAt, inizio, fine int64, trovato func(tipo string, da, a int64) bool) {
	for pos := inizio; pos+8 <= fine; {
		h, err := leggi(r, pos, 8)
		if err != nil {
			return
		}
		lungo, intestazione := int64(binary.BigEndian.Uint32(h)), int64(8)
		if lungo == 1 {
			esteso, err := leggi(r, pos+8, 8)
			if err != nil {
				return
			}
			lungo, intestazione = int64(binary.BigEndian.Uint64(esteso)), 16
		} else if lungo == 0 {
			lungo = fine - pos
		}
		if lungo < intestazione || !trovato(string(h[4:]), pos+intestazione, pos+lungo) {
			return
		}
		pos += lungo
	}
}

var uuidCanon = []byte{0x85, 0xc0, 0xb6, 0x87, 0x82, 0x0f, 0x11, 0xe0,
	0x81, 0x11, 0xf4, 0xce, 0x46, 0x2b, 0x6a, 0x48}

// Nei CR3 i metadati stanno in moov > uuid Canon > CMT1 (IFD0) e CMT2 (EXIF).
func leggiCR3(r io.ReaderAt, tag map[uint16]valore) error {
	err := errFormato
	cercaBox(r, 0, 1<<40, func(tipo string, da, a int64) bool {
		if tipo != "moov" {
			return true
		}
		cercaBox(r, da, a, func(tipo string, da, a int64) bool {
			if tipo != "uuid" {
				return true
			}
			if id, e := leggi(r, da, 16); e != nil || !bytes.Equal(id, uuidCanon) {
				return true
			}
			cercaBox(r, da+16, a, func(tipo string, da, _ int64) bool {
				if tipo == "CMT1" || tipo == "CMT2" {
					err = leggiTIFF(r, da, tag)
				}
				return err == nil || err == errFormato
			})
			return false
		})
		return false
	})
	return err
}

func leggiJPEG(r io.ReaderAt, base int64, tag map[uint16]valore) error {
	for pos := base + 2; ; {
		h, err := leggi(r, pos, 10)
		if err != nil {
			return err
		}
		if h[0] != 0xFF || h[1] == 0xDA {
			return errFormato
		}
		if h[1] == 0xE1 && string(h[4:10]) == "Exif\x00\x00" {
			return leggiTIFF(r, pos+10, tag)
		}
		pos += 2 + int64(binary.BigEndian.Uint16(h[2:]))
	}
}

func leggiTIFF(r io.ReaderAt, base int64, tag map[uint16]valore) error {
	h, err := leggi(r, base, 8)
	if err != nil {
		return err
	}
	var ordine binary.ByteOrder
	switch string(h[:2]) {
	case "II":
		ordine = binary.LittleEndian
	case "MM":
		ordine = binary.BigEndian
	default:
		return errFormato
	}
	if err := leggiIFD(r, base, int64(ordine.Uint32(h[4:])), ordine, tag); err != nil {
		return err
	}
	if exif, ok := tag[tagExifIFD]; ok {
		delete(tag, tagExifIFD)
		return leggiIFD(r, base, int64(exif.numero), ordine, tag)
	}
	return nil
}

var dimensioni = map[uint16]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 7: 1, 9: 4, 10: 8, 13: 4}

func leggiIFD(r io.ReaderAt, base, pos int64, ordine binary.ByteOrder, tag map[uint16]valore) error {
	h, err := leggi(r, base+pos, 2)
	if err != nil {
		return err
	}
	voci, err := leggi(r, base+pos+2, 12*int(ordine.Uint16(h)))
	if err != nil {
		return err
	}
	for ; len(voci) >= 12; voci = voci[12:] {
		id, tipo := ordine.Uint16(voci), ordine.Uint16(voci[2:])
		switch id {
		case tagModello, tagExifIFD, tagPosa, tagApertura, tagISO, tagISOEsteso,
			tagData, tagFocale, tagLente, tagStrisce, tagVerso, tagLunghezza:
		default:
			continue
		}
		n := int64(ordine.Uint32(voci[4:])) * int64(dimensioni[tipo])
		if n == 0 || n > 4096 {
			continue
		}
		dati := voci[8:12]
		if n > 4 {
			if dati, err = leggi(r, base+int64(ordine.Uint32(dati)), int(n)); err != nil {
				continue
			}
		}
		var v valore
		switch tipo {
		case 2:
			testo, _, _ := strings.Cut(string(dati[:n]), "\x00")
			v.testo = strings.TrimSpace(testo)
		case 3:
			v.numero = float64(ordine.Uint16(dati))
		case 4, 13:
			v.numero = float64(ordine.Uint32(dati))
		case 5:
			if d := ordine.Uint32(dati[4:]); d != 0 {
				v.numero = float64(ordine.Uint32(dati)) / float64(d)
			}
		}
		tag[id] = v
	}
	return nil
}
