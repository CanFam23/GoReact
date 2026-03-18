package main

import (
	"fmt"
	"math/rand"
	"time"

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

	gameStart := time.Now()
	gameLength := 30 * time.Second

	circle := imdraw.New(nil)
	circlePos := pixel.V(win.Bounds().W()/2, win.Bounds().H()/2)
	radius := 10.0
	clickStart := time.Now()

	times := []time.Duration{}

	for !win.Closed() {
		if time.Since(gameStart) > gameLength {
			fmt.Println("End Game")
			fmt.Println(averageTime(times))
			win.SetClosed(true)
			break
		}
		win.Clear(colornames.Skyblue)

		if win.JustPressed(pixel.MouseButtonLeft) {
			if pointInCircle(win.MousePosition(), circlePos, radius) {
				fmt.Println(time.Since(clickStart))
				times = append(times, time.Since(clickStart))
				clickStart = time.Now()
				circlePos = pixel.V(
					radius/2+(rand.Float64()*win.Bounds().W()-radius/2),
					radius/2+(rand.Float64()*win.Bounds().H()-radius/2),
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

func averageTime(times []time.Duration) time.Duration {
	if len(times) == 0 {
		return 0
	}

	var sum time.Duration
	for _, v := range times {
		sum += v
	}

	return sum / time.Duration(len(times))
}
