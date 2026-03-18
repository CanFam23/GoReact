package main

import (
	"math/rand"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"github.com/gopxl/pixel/v2/ext/imdraw"
	"golang.org/x/image/colornames"
)

func main() {
	opengl.Run(run)
}

func run() {
	cfg := opengl.WindowConfig{
		Title:  "Pixel Rocks!",
		Bounds: pixel.R(0, 0, 1024, 768),
		VSync:  true,
	}
	win, err := opengl.NewWindow(cfg)
	if err != nil {
		panic(err)
	}

	circle := imdraw.New(nil)
	circlePos := pixel.V(win.Bounds().W()/2, win.Bounds().H()/2)
	radius := 10.0

	for !win.Closed() {
		win.Clear(colornames.Skyblue)

		if win.JustPressed(pixel.MouseButtonLeft) {
			if pointInCircle(win.MousePosition(), circlePos, radius) {
				circlePos = pixel.V(
					rand.Float64()*win.Bounds().W(),
					rand.Float64()*win.Bounds().H(),
				)
			}
		}

		circle.Clear() // remove previously drawn geometry
		circle.Color = colornames.Red
		circle.Push(circlePos)
		circle.Circle(radius, 0)

		circle.Draw(win)
		win.Update()
	}
}

func pointInCircle(p, center pixel.Vec, radius float64) bool {
	dx := p.X - center.X
	dy := p.Y - center.Y
	return dx*dx+dy*dy <= radius*radius
}
