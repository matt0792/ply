//go:build js && wasm

// build: GOOS=js GOARCH=wasm go build -o web/ply.wasm ./cmd/web

package main

import (
	"bytes"
	"log"
	"syscall/js"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matt0792/ply/ply"
	"github.com/matt0792/ply/viewer"
)

func main() {
	files := make(chan []byte, 1)

	js.Global().Set("loadPly", js.FuncOf(func(this js.Value, args []js.Value) any {
		src := args[0]
		b := make([]byte, src.Get("length").Int())
		js.CopyBytesToGo(b, src)
		files <- b
		return nil
	}))

	b := <-files

	model, err := ply.StreamDownsample(bytes.NewReader(b), 500_000, 0.1)
	if err != nil {
		log.Fatal(err)
	}

	w := viewer.NewWindow(model.Splats, viewer.WithZBins(1024), viewer.WithRenderScale(0.50))

	document := js.Global().Get("document")
	document.Call("querySelector", "canvas").Call("focus")
	js.Global().Get("parent").Call("postMessage", "ply-loaded", js.Global().Get("location").Get("origin"))

	if err := ebiten.RunGame(webWindow{w}); err != nil {
		log.Fatal(err)
	}
}

type webWindow struct {
	*viewer.Window
}

func (w webWindow) Update() error {
	locked := js.Global().Get("document").Get("pointerLockElement").Truthy()
	if w.InFirstPerson() && locked && ebiten.CursorMode() != ebiten.CursorModeCaptured {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)
	}

	err := w.Window.Update()
	js.Global().Set("plyWantsPointerLock", w.InFirstPerson())
	return err
}
