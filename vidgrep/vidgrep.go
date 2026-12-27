package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

/*
  26 Dec 26 -- Started typing this in from Linux Magazine #311, Oct 2026, p 44ff that I read while in Fla
*/

func readInput() []*Tile {
	var tiles []*Tile
	sc := bufio.NewScanner(os.Stdin)
	for sc.Scan() {
		p := sc.Text()
		if strings.ToLower(filepath.Ext(p)) == ".mov" {
			tiles = append(tiles, NewTile(p))
		}
	}
	return tiles
}

func main() {
	tiles := readInput()
	a := app.New()
	w := a.NewWindow("Select clips")
	cols := 4
	grid := container.NewGridWithColumns(cols)
	scroll := container.NewScroll(grid)
	for _, tile := range tiles {
		grid.Add(tile)
	}
	go updateGifs(tiles)
	done := widget.NewButton("Done", func() {
		w.Close()
	})
	w.SetContent(container.NewBorder(nil, done, nil, nil, scroll))
	w.Resize(fyne.NewSize(800, 600))
	w.Canvas().SetOnTypedKey(
		func(ev *fyne.KeyEvent) {
			key := string(ev.Name)
			switch key {
			case "Q":
				w.Close()
			}
		})
	w.ShowAndRun()
	for _, tile := range tiles {
		if tile.Selected {
			fmt.Println(tile.Path)
		}
	}
}
