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

	opts []WindowOpt

	maxSize int
}

func NewBrowser(path string, maxSize int, opts ...WindowOpt) *Browser {
	if path == "" {
		log.Fatal("empty path")
	}

	b := &Browser{
		currentIdx: 0,
		paths:      []string{},
		opts:       opts,
		maxSize:    maxSize,
	}

	// single file
	if filepath.Ext(path) == ".ply" {
		b.paths = append(b.paths, path)

		b.setWindow(path)

		return b
	}

	files, err := os.ReadDir(path)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".ply" {
			continue
		}

		b.paths = append(b.paths, filepath.Join(path, file.Name()))
	}

	if len(b.paths) == 0 {
		log.Fatal("no .ply files found in " + path)
	}

	b.setWindow(b.paths[0])

	return b
}

func (b *Browser) Update() error {
	if b.Window == nil {
		w, err := Open(b.paths[b.currentIdx%len(b.paths)], b.maxSize)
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
		b.setWindow(b.paths[b.currentIdx])
	}

	return b.Window.Update()
}

func (b *Browser) setWindow(path string) {
	w, err := Open(path, b.maxSize, b.opts...)
	if err != nil {
		log.Fatal(err)
	}
	b.Window = w
}
