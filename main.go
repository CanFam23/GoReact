package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand/v2"
	"time"

	"github.com/gopxl/pixel/v2"
	"github.com/gopxl/pixel/v2/backends/opengl"
	"github.com/gopxl/pixel/v2/ext/imdraw"
	"github.com/gopxl/pixel/v2/ext/text"
	"golang.org/x/image/colornames"
	"golang.org/x/image/font/basicfont"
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

	showHomeScreen(win)

	gameStart := time.Now()
	gameLength := 10 * time.Second

	circle := imdraw.New(nil)
	radius := 10.0

	// Text setup
	timerAtlas := text.NewAtlas(basicfont.Face7x13, text.ASCII)
	timerText := text.New(pixel.V(15, win.Bounds().H()-25), timerAtlas)

	// Reserve space for timer in top-left corner so the circle cannot spawn there.
	timerSafeZone := pixel.R(
		0,
		win.Bounds().H()-40,
		170,
		win.Bounds().H(),
	)

	circlePos := spawnCircleOutsideZone(win.Bounds(), radius, timerSafeZone)
	clickStart := time.Now()

	times := []time.Duration{}
	numClicks := 0

	for !win.Closed() {
		elapsed := time.Since(gameStart)
		timeLeft := gameLength - elapsed

		if timeLeft <= 0 {
			fmt.Println("End Game")
			avg := averageTime(times).Seconds()

			score := 0.0
			if avg > 0 {
				score = math.Round(float64(numClicks) / avg)
			}

			fmt.Println(score)
			win.SetClosed(true)
			break
		}

		win.Clear(colornames.Skyblue)

		if win.JustPressed(pixel.MouseButtonLeft) {
			if pointInCircle(win.MousePosition(), circlePos, radius) {
				clickTime := time.Since(clickStart)
				fmt.Println(clickTime)
				times = append(times, clickTime)
				numClicks++
				clickStart = time.Now()

				circlePos = spawnCircleOutsideZone(win.Bounds(), radius, timerSafeZone)
			}
		}

		// Draw circle
		circle.Clear()
		circle.Color = colornames.Red
		circle.Push(circlePos)
		circle.Circle(radius, 0)
		circle.Draw(win)

		// Draw timer text in top-left corner
		timerText.Clear()
		timerText.Color = color.Black
		fmt.Fprintf(timerText, "Time Left: %.1f", timeLeft.Seconds())
		timerText.Draw(win, pixel.IM)

		win.Update()
	}
}

func showHomeScreen(win *opengl.Window) {
	atlas := text.NewAtlas(basicfont.Face7x13, text.ASCII)

	// Layout
	titlePos := pixel.V(win.Bounds().W()/2-100, win.Bounds().H()-60)
	bodyPos := pixel.V(80, win.Bounds().H()-150)

	buttonRect := pixel.R(
		win.Bounds().W()/2-70,
		70,
		win.Bounds().W()/2+70,
		120,
	)

	// Static text objects
	titleTxt := text.New(titlePos, atlas)
	titleTxt.Color = colornames.White
	fmt.Fprintln(titleTxt, "GoReact")

	bodyTxt := text.New(bodyPos, atlas)
	bodyTxt.Color = colornames.White
	fmt.Fprintln(bodyTxt, "Test your reaction speed.")
	fmt.Fprintln(bodyTxt, "")
	fmt.Fprintln(bodyTxt, "Instructions")
	fmt.Fprintln(bodyTxt, "• Click as many circles as you can in 30 seconds")
	fmt.Fprintln(bodyTxt, "• Each click records your reaction time")
	fmt.Fprintln(bodyTxt, "• Final result = number of clicks / average reaction time")

	buttonLabel := text.New(
		pixel.V(buttonRect.Min.X+45, buttonRect.Min.Y+18),
		atlas,
	)
	buttonLabel.Color = colornames.Black
	fmt.Fprintln(buttonLabel, "START")

	button := imdraw.New(nil)

	for !win.Closed() {
		mouse := win.MousePosition()
		hovered := buttonRect.Contains(mouse)

		win.Clear(colornames.Darkslateblue)

		// Button
		button.Clear()
		if hovered {
			button.Color = colornames.Lightgreen
		} else {
			button.Color = colornames.Skyblue
		}
		button.Push(buttonRect.Min, buttonRect.Max)
		button.Rectangle(0)

		// Button border
		button.Color = colornames.White
		button.Push(buttonRect.Min, buttonRect.Max)
		button.Rectangle(2)

		// Draw UI
		titleTxt.Draw(win, pixel.IM.Scaled(titlePos, 4))
		bodyTxt.Draw(win, pixel.IM.Scaled(bodyPos, 2))
		button.Draw(win)
		buttonLabel.Draw(win, pixel.IM)

		if win.JustPressed(pixel.MouseButtonLeft) && hovered {
			return
		}

		win.Update()
	}
}

func spawnCircleOutsideZone(bounds pixel.Rect, radius float64, forbidden pixel.Rect) pixel.Vec {
	for {
		pos := pixel.V(
			radius+rand.Float64()*(bounds.W()-2*radius),
			radius+rand.Float64()*(bounds.H()-2*radius),
		)

		// Treat the circle like a bounding box for overlap testing
		circleRect := pixel.R(
			pos.X-radius,
			pos.Y-radius,
			pos.X+radius,
			pos.Y+radius,
		)

		if !rectsOverlap(circleRect, forbidden) {
			return pos
		}
	}
}

func rectsOverlap(a, b pixel.Rect) bool {
	return a.Min.X < b.Max.X &&
		a.Max.X > b.Min.X &&
		a.Min.Y < b.Max.Y &&
		a.Max.Y > b.Min.Y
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
