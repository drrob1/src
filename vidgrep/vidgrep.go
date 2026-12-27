package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

/*
  26 Dec 26 -- Started typing this in from Linux Magazine #311, Oct 2026, p 44ff that I read while in Fla
  27 Dec 26 -- It compiled yesterday.  I changed the file extension validation routine to include all video extensions, not just the original "mov"
*/

func readInput() []*Tile {
	var tiles []*Tile
	sc := bufio.NewScanner(os.Stdin)
	videoFileExp := regexp.MustCompile("(mov)|(mp4)|(wmv)|(webm)|(mkv)")
	fmt.Printf("videoFilesExp: %s\n", videoFileExp.String())
	for sc.Scan() {
		p := sc.Text()
		ext := strings.ToLower(filepath.Ext(p))
		fmt.Printf("p: %s, ext: %s\n", p, ext)
		if videoFileExp.MatchString(ext) {
			tiles = append(tiles, NewTile(p))
		}
	}
	fmt.Println("tiles:", len(tiles))
	if len(tiles) > 0 {
		for _, tile := range tiles {
			fmt.Printf("%s  ", tile.Path)
		}
		fmt.Println()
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
