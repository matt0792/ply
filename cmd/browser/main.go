package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/viewer"
)

func main() {

	// f, err := os.Open("/Users/matthewthompson/Downloads/Winter Garden. Jastrzębia Góra. Poland. LCC PLY 3Dtiles files for your reseaches/scene.ply")
	// if err != nil {
	// 	panic(err)
	// }
	// defer f.Close()

	// sampled, err := ply.StreamDownsample(f, 4_000_000)
	// if err != nil {
	// 	panic(err)
	// }

	// out, err := os.Create("./testdata/garden4.ply")
	// if err != nil {
	// 	panic(err)
	// }
	// defer out.Close()

	// if _, err := sampled.WriteTo(out); err != nil {
	// 	panic(err)
	// }
	// os.Exit(0)

	dirPath := flag.String("path", "testdata", "input file or directory")
	zBins := flag.Int("z-bins", 256, "number of depth bins for sorting")
	// baseRadius := flag.Float64("radius", 0.05, "base splat radius")
	isDebug := flag.Bool("debug", false, "print debug stats")
	fullScreen := flag.Bool("fullscreen", false, "start the program in fullscreen mode")
	// useVertices := flag.Bool("pixels", false, "render pixels")
	flag.Parse()

	opts := []viewer.WindowOpt{
		viewer.WithZBins(*zBins),
		// viewer.WithBaseRadius(float32(*baseRadius)),
		viewer.WithDebug(*isDebug),
		// viewer.WithVertices(!*useVertices),
	}

	b := viewer.NewBrowser(*dirPath, opts...)
	g := viewer.WrapESC(b)

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullScreen)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
