package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

type MultiWindow struct {
	currentIdx int
	files      []string
	current    Window

	isKeyHeld bool
}

func NewMultiWindow(dirPath string) *MultiWindow {
	mw := &MultiWindow{
		currentIdx: 0,
		files:      []string{},
	}

	files, err := os.ReadDir(dirPath)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".ply" {
			continue
		}

		mw.files = append(mw.files, filepath.Join(dirPath, file.Name()))
	}

	mw.current = *makeWindow(mw.files[0])

	return mw
}

func (mw *MultiWindow) Update() error {
	shouldCycle := false
	if inpututil.IsKeyJustPressed(ebiten.KeyComma) {
		mw.currentIdx = (mw.currentIdx - 1 + len(mw.files)) % len(mw.files)
		shouldCycle = true
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPeriod) {
		mw.currentIdx = (mw.currentIdx + 1) % len(mw.files)
		shouldCycle = true
	}

	if shouldCycle {
		mw.current = *makeWindow(mw.files[mw.currentIdx])
	}

	return mw.current.Update()
}

func (mw *MultiWindow) Draw(screen *ebiten.Image) {
	mw.current.Draw(screen)
}

func (mw *MultiWindow) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}
