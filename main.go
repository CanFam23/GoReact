package main

import (
	"fmt"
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

const gameLength = 30 * time.Second
const radius = 10.0

// main starts the OpenGL event loop
func main() {
	opengl.Run(run)
}

// run initializes the window and handles full game sessions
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

	// Overall game-loop
	for !win.Closed() {
		gameStart := time.Now()

		// Initial circle
		circle := imdraw.New(nil)
		circlePos := pixel.V(win.Bounds().W()/2, win.Bounds().H()/2)
		clickStart := time.Now()

		// User stats
		times := []time.Duration{}
		numClicks := 0

		timerAtlas := text.NewAtlas(basicfont.Face7x13, text.ASCII)
		timerText := text.New(pixel.V(15, win.Bounds().H()-25), timerAtlas)

		// Keep circles out of the timer area so they stay fully clickable
		timerSafeZone := pixel.R(
			0,
			win.Bounds().H()-40,
			170,
			win.Bounds().H(),
		)

		circlePos = spawnCircleOutsideZone(win.Bounds(), radius, timerSafeZone)

		restart := false

		// This inner loop runs one timed round
		for !win.Closed() {
			elapsed := time.Since(gameStart)
			timeLeft := gameLength - elapsed

			if timeLeft <= 0 {
				avg := averageTime(times).Seconds()

				score := 0.0
				if avg > 0 {
					// Higher score means more clicks in less average time
					score = math.Round(float64(numClicks) / avg)
				}

				restart = showGameOverScreen(win, score, numClicks, avg)
				break
			}

			win.Clear(colornames.Skyblue)

			// Check if user clicked on the circle
			if win.JustPressed(pixel.MouseButtonLeft) {
				if pointInCircle(win.MousePosition(), circlePos, radius) {
					clickTime := time.Since(clickStart)
					times = append(times, clickTime)
					numClicks++
					clickStart = time.Now()

					circlePos = spawnCircleOutsideZone(win.Bounds(), radius, timerSafeZone)
				}
			}

			circle.Clear()
			circle.Color = colornames.Red
			circle.Push(circlePos)
			circle.Circle(radius, 0)
			circle.Draw(win)

			timerText.Clear()
			timerText.Color = colornames.Black
			fmt.Fprintf(timerText, "Time Left: %.1f", timeLeft.Seconds())
			timerText.Draw(win, pixel.IM)

			win.Update()
		}

		if win.Closed() {
			return
		}

		if !restart {
			return
		}
	}
}

// showGameOverScreen draws the summary and returns true if Play Again is pressed
func showGameOverScreen(win *opengl.Window, score float64, clicks int, avg float64) bool {
	atlas := text.NewAtlas(basicfont.Face7x13, text.ASCII)

	titlePos := pixel.V(win.Bounds().W()/2-120, win.Bounds().H()-80)
	bodyPos := pixel.V(win.Bounds().W()/2-180, win.Bounds().H()/2+40)

	playAgainRect := pixel.R(
		win.Bounds().W()/2-170,
		100,
		win.Bounds().W()/2-20,
		150,
	)

	quitRect := pixel.R(
		win.Bounds().W()/2+20,
		100,
		win.Bounds().W()/2+170,
		150,
	)

	titleTxt := text.New(titlePos, atlas)
	titleTxt.Color = colornames.White
	fmt.Fprintln(titleTxt, "Game Over")

	bodyTxt := text.New(bodyPos, atlas)
	bodyTxt.Color = colornames.White
	fmt.Fprintf(bodyTxt, "Score: %.0f\n", score)
	fmt.Fprintf(bodyTxt, "Circles Clicked: %d\n", clicks)
	fmt.Fprintf(bodyTxt, "Average Reaction Time: %.3f sec\n", avg)

	playAgainLabel := text.New(
		pixel.V(playAgainRect.Min.X+25, playAgainRect.Min.Y+18),
		atlas,
	)
	playAgainLabel.Color = colornames.Black
	fmt.Fprintln(playAgainLabel, "PLAY AGAIN")

	quitLabel := text.New(
		pixel.V(quitRect.Min.X+55, quitRect.Min.Y+18),
		atlas,
	)
	quitLabel.Color = colornames.Black
	fmt.Fprintln(quitLabel, "QUIT")

	buttons := imdraw.New(nil)

	// Display game over screen until one of the buttons is pressed
	for !win.Closed() {
		mouse := win.MousePosition()
		playAgainHovered := playAgainRect.Contains(mouse)
		quitHovered := quitRect.Contains(mouse)

		win.Clear(colornames.Darkslateblue)

		buttons.Clear()

		if playAgainHovered {
			buttons.Color = colornames.Lightgreen
		} else {
			buttons.Color = colornames.Skyblue
		}
		buttons.Push(playAgainRect.Min, playAgainRect.Max)
		buttons.Rectangle(0)

		buttons.Color = colornames.White
		buttons.Push(playAgainRect.Min, playAgainRect.Max)
		buttons.Rectangle(2)

		if quitHovered {
			buttons.Color = colornames.Indianred
		} else {
			buttons.Color = colornames.Skyblue
		}
		buttons.Push(quitRect.Min, quitRect.Max)
		buttons.Rectangle(0)

		buttons.Color = colornames.White
		buttons.Push(quitRect.Min, quitRect.Max)
		buttons.Rectangle(2)

		titleTxt.Draw(win, pixel.IM.Scaled(titlePos, 4))
		bodyTxt.Draw(win, pixel.IM.Scaled(bodyPos, 2))
		buttons.Draw(win)
		playAgainLabel.Draw(win, pixel.IM)
		quitLabel.Draw(win, pixel.IM)

		if win.JustPressed(pixel.MouseButtonLeft) {
			if playAgainHovered {
				return true
			}
			if quitHovered {
				return false
			}
		}

		win.Update()
	}

	return false
}

// showHomeScreen displays instructions and waits for the player to start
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
	fmt.Fprintln(bodyTxt, "- Click as many circles as you can in 30 seconds")
	fmt.Fprintln(bodyTxt, "- Each click records your reaction time")
	fmt.Fprintln(bodyTxt, "- Final result = number of clicks / average reaction time")

	buttonLabel := text.New(
		pixel.V(buttonRect.Min.X+45, buttonRect.Min.Y+18),
		atlas,
	)
	buttonLabel.Color = colornames.Black
	fmt.Fprintln(buttonLabel, "START")

	button := imdraw.New(nil)

	// Show home screen until start is pressed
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

// spawnCircleOutsideZone returns a random circle center that avoids the forbidden area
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

// rectsOverlap reports whether two axis-aligned rectangles intersect
func rectsOverlap(a, b pixel.Rect) bool {
	return a.Min.X < b.Max.X &&
		a.Max.X > b.Min.X &&
		a.Min.Y < b.Max.Y &&
		a.Max.Y > b.Min.Y
}

// pointInCircle reports whether p lies inside the circle centered at center
func pointInCircle(p, center pixel.Vec, radius float64) bool {
	dx := p.X - center.X
	dy := p.Y - center.Y
	return dx*dx+dy*dy <= radius*radius
}

// averageTime returns the mean duration for all recorded click times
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
