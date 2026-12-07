package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/LLLin000/asterui/gallery"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "AsterUI Gallery",
			Width:     1360,
			Height:    900,
			MinWidth:  380,
			MinHeight: 600,
			Content: ui.View(func() {
				gallery.App()
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
