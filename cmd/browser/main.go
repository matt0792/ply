package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/viewer"
)

func main() {
	dirPath := flag.String("path", "testdata", "input file or directory")
	zBins := flag.Int("z-bins", 256, "number of depth bins for sorting")
	baseRadius := flag.Float64("radius", 0.05, "base splat radius")
	isDebug := flag.Bool("debug", false, "print debug stats")
	fullScreen := flag.Bool("fullscreen", false, "start the program in fullscreen mode")
	useVertices := flag.Bool("vertices", true, "render vertices instead of points")
	flag.Parse()

	opts := []viewer.WindowOpt{
		viewer.WithZBins(*zBins),
		viewer.WithBaseRadius(float32(*baseRadius)),
		viewer.WithDebug(*isDebug),
		viewer.WithVertices(*useVertices),
	}

	b := viewer.NewBrowser(*dirPath, opts...)
	g := viewer.WrapESC(b)

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullScreen)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
