package main

import (
	"flag"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/viewer"
)

func main() {
	dirPath := flag.String("path", "testdata", "input file or directory")
	dRes := flag.Int("depth-res", 3, "depth resulution")
	isDebug := flag.Bool("debug", false, "print debug stats")
	fullScreen := flag.Bool("fullscreen", false, "start the program in fullscreen mode")
	maxSize := flag.Int("max-size", 0, "max amount of spats to parse per file. 0 to parse all.")
	flag.Parse()

	zBins := 256
	for range *dRes - 1 {
		zBins *= 2
	}

	opts := []viewer.WindowOpt{
		viewer.WithZBins(zBins),
		viewer.WithDebug(*isDebug),
	}

	b := viewer.NewBrowser(*dirPath, *maxSize, opts...)
	g := viewer.WrapESC(b)

	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetFullscreen(*fullScreen)

	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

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
