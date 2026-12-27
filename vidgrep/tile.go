package main

import (
	"image/color"
	"os/exec"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	xwidget "fyne.io/x/fyne/widget"
)

/*
  26 Dec 26 -- Started typing this in from Linux Magazine #311, Oct 2026, p 44ff that I read while in Fla
*/

type Tile struct {
	widget.BaseWidget
	Path     string
	content  *fyne.Container
	border   *canvas.Rectangle
	vbox     *fyne.Container
	Selected bool // indicates whether the widget has been selected by user clicking on it.  Tapped() updates the Selected field and changes the border color to blue.
}

var PeepSize = fyne.NewSize(100, 100)

// NewTile -- Constructor accepts the name of a video file to be displayed, sets text in label widget to it.  Initially, the tile only displays the gray rectangle defined as NewRectangle
//  below.

//		Initially the border stroke color is white to indicate that it's not selected.  That is, it's there but not visible.  Later, main() will call Update() to replace the gray rectangle
//	 with an animated GIF image.
func NewTile(path string) *Tile {
	t := &Tile{
		Path: path,
	}
	t.border = canvas.NewRectangle(color.Transparent)
	t.border.StrokeColor = color.White
	t.border.StrokeWidth = 2
	rect := canvas.NewRectangle(color.Gray{Y: 128})
	rect.SetMinSize(PeepSize)
	label := widget.NewLabel(filepath.Base(path))
	label.Alignment = fyne.TextAlignCenter
	t.vbox = container.NewVBox(
		rect,
		label,
	)
	t.content = container.NewMax(
		t.border,
		container.NewPadded(t.vbox),
	)
	t.ExtendBaseWidget(t)
	return t
}

func (t *Tile) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.content)
}

func (t *Tile) Tapped(*fyne.PointEvent) { // left click
	if t.Selected {
		t.Selected = false
		t.border.StrokeColor = color.White
	} else {
		t.Selected = true
		blue := color.RGBA{0, 0, 255, 255}
		t.border.StrokeColor = blue
	}
	t.border.Refresh()
}

func (t *Tile) TappedSecondary(*fyne.PointEvent) { // right click
	cmd := exec.Command("/bin/sh", "vlc", t.Path)
	err := cmd.Start()
	if err != nil {
		panic(err)
	}
}

func (t *Tile) Update(gif *xwidget.AnimatedGif) {
	fyne.Do(func() {
		gif.SetMinSize(PeepSize)
		t.vbox.Objects[0] = gif
		t.vbox.Refresh()
	})
}
