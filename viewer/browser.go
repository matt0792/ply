package viewer

import (
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type Browser struct {
	*Window

	currentIdx int
	paths      []string
}

func NewBrowser(dirPath string) *Browser {
	b := &Browser{
		currentIdx: 0,
		paths:      []string{},
	}

	files, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".ply" {
			continue
		}

		b.paths = append(b.paths, filepath.Join(dirPath, file.Name()))
	}

	if len(b.paths) == 0 {
		log.Fatal("no .ply files found in " + dirPath)
	}

	w, err := Open(b.paths[0])
	if err != nil {
		log.Fatal(err)
	}
	b.Window = w

	return b
}

func (b *Browser) Update() error {
	if b.Window == nil {
		w, err := Open(b.paths[b.currentIdx%len(b.paths)])
		if err != nil {
			return err
		}
		b.Window = w
	}

	shouldCycle := false
	if inpututil.IsKeyJustPressed(ebiten.KeyComma) {
		b.currentIdx = (b.currentIdx - 1 + len(b.paths)) % len(b.paths)
		shouldCycle = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPeriod) {
		b.currentIdx = (b.currentIdx + 1) % len(b.paths)
		shouldCycle = true
	}

	if shouldCycle {
		w, err := Open(b.paths[b.currentIdx])
		if err != nil {
			return err
		}
		b.Window = w
	}

	return b.Window.Update()
}
