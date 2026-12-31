package main

import (
	"testing"

	"github.com/gogpu/gg"

	"umbralwatch/internal/dossier"
)

func TestEveryDossierEntryHasArtwork(t *testing.T) {
	for _, e := range dossier.Entries {
		cc := gg.NewContext(200, 200)
		drawArtwork(cc, e.ID, 100, 100, 200)
		_ = cc.FlushGPU()
		img := cc.Image()
		painted := 0
		for y := range 200 {
			for x := range 200 {
				if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
					painted++
				}
			}
		}
		if painted < 1000 {
			t.Errorf("%s: only %d pixels drawn", e.ID, painted)
		}
		_ = cc.Close()
	}
	if len(artworks) != len(dossier.Entries) {
		t.Errorf("%d artworks for %d entries", len(artworks), len(dossier.Entries))
	}
}
