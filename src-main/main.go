package main

import (
	"log"

	"github.com/egoist/mygo"
)

func main() {
	mygo.Bind(NewBridge())

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Width:  960,
			Height: 640,
			URL:    "/",
			Hidden: true,
		})
		win.OnReadyToShow(win.Show)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
