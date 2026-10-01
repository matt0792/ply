package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/viewer"
	"github.com/sqweek/dialog"
)

func main() {
	dirPath := flag.String("path", "", "input file or directory")
	dRes := flag.Int("depth-res", 3, "depth resulution")
	isDebug := flag.Bool("debug", false, "print debug stats")
	fullScreen := flag.Bool("fullscreen", false, "start the program in fullscreen mode")
	maxSize := flag.Int("max-size", 0, "max amount of spats to parse per file. 0 to parse all.")
	flag.Parse()

	if *dirPath == "" {
		*dirPath = readFromPicker()
	}

	zBins := 256
	for range *dRes - 1 {
		zBins *= 2
	}

	opts := []viewer.WindowOpt{
		viewer.WithZBins(zBins),
		viewer.WithDebug(*isDebug),
	}

	w, err := viewer.Open(*dirPath, *maxSize, opts...)
	if err != nil {
		panic(err)
	}
	g := viewer.WrapESC(w)

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullScreen)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

func readFromPicker() string {
	filename, err := dialog.File().Filter("splats", "ply").Load()
	if err != nil {
		if errors.Is(err, dialog.ErrCancelled) {
			os.Exit(0)
		}
		log.Fatalf("error picking file: %v", err)
	}

	return filename
}
