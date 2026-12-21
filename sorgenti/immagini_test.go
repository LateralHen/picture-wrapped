package main

import (
	"testing"
	"time"
)

// Le immagini salvate devono essere l'ultimo fotogramma dell'animazione.
func TestUltimoFotogramma(t *testing.T) {
	foto := make([]Foto, 40)
	for i := range foto {
		foto[i] = Foto{Nome: "a", Macchina: "X", Lente: "L 1", Focale: 35, ISO: 12500, Apertura: 2,
			Quando: time.Date(2026, 5, 1+i%9, 12, i, 0, 0, time.UTC)}
	}
	scene, err := prepara(riassumi(foto, "2026"), "")
	if err != nil || len(scene) != len(serie) {
		t.Fatal(len(scene), err)
	}
	a, b := nuovaTela(), nuovaTela()
	for _, sc := range scene {
		sc.fotogramma(a, sc.durata)
		for s := 0.0; s < sc.durata; s += 0.37 {
			sc.fotogramma(b, s)
		}
		sc.fotogramma(b, sc.durata+9)
		if string(a.Pix) != string(b.Pix) {
			t.Error(sc.nome, "cambia dopo la fine")
		}
	}
}

func BenchmarkFotogramma(b *testing.B) {
	foto := []Foto{{Nome: "a", Macchina: "X", Lente: "XF18-55mmF2.8-4 R LM OIS", Focale: 35, ISO: 12800, Quando: time.Now()}}
	scene, _ := prepara(riassumi(foto, "2026"), "")
	t := nuovaTela()
	for _, sc := range scene {
		b.Run(sc.nome, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				sc.fotogramma(t, sc.durata*0.8)
			}
		})
	}
}
