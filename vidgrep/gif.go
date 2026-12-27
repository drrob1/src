package main

import (
	"bytes"
	"fmt"
	"log"
	"os/exec"
	"sync"

	"fyne.io/fyne/v2/storage"
	xwidget "fyne.io/x/fyne/widget"
)

/*
  26 Dec 26 -- Started typing this in from Linux Magazine #311, Oct 2026, p 44ff that I read while in Fla
*/

func updateGifs(tiles []*Tile) {
	var mu sync.Mutex
	sem := make(chan struct{}, 4)
	for i, tile := range tiles {
		//i, tile := i, tile // shadow not needed as of Go 1.22

		go func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			//tmp := filepath.Join(os.TempDir(), fmt.Sprintf("preview-%d.gif", i))
			tmp := fmt.Sprintf("preview-%d.gif", i)
			if err := generateGif(tile.Path, tmp); err != nil {
				log.Println(err)
				return
			}

			g, err := xwidget.NewAnimatedGif(storage.NewFileURI(tmp))
			if err != nil {
				log.Println(err)
				return
			}
			g.Start()
			mu.Lock()
			tile.Update(g)
			mu.Unlock()
		}()
	}
}

func generateGif(in, out string) error {
	cmd := exec.Command("ffmpeg",
		// "‑y", not working for me.  Getting error about output format for -v.  Not sure why 'y' becomes 'v'
		"‑i", in,
		"‑ss", "10",
		"‑t", "3",
		"‑vf", "fps=10,scale=200:‑1:flags=lanczos", out,
	)
	fmt.Println("ffmpeg:", cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("%v: %s", err, stderr.String())
	}
	return nil
}
