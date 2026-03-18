# GoReact

A small reaction-speed game written in Go using Pixel/OpenGL.

## Project Description

GoReact is a simple circle-clicking game that runs in a desktop window.
You click as many circles as possible before time runs out, and the game tracks your reaction speed.

## Setup And Run

### Requirements

- Go 1.25.0 (or compatible)
- A system that supports OpenGL window rendering

### Install Dependencies

```bash
go mod download
```

### Run

```bash
go run .
```

When the home screen appears:

- Click `START`

During the game:

- Left-click the red circle as quickly as possible

When the timer ends:

- Click `PLAY AGAIN` to restart
- Click `QUIT` to end the session

At any time:

- Close the game window to quit

## Notes

- Default window size is `1024x768`
- Current round length is `30` seconds
- Circles are prevented from spawning over the timer text area
- Current score formula is roughly `clicks / average reaction time`

## Future Improvements

- Add high-score tracking
- Add configurable round length and difficulty scaling
- Add sound effects and visual feedback for clicks
- Add keyboard accessibility options

## Citation

This project uses the Pixel game library:

https://github.com/gopxl/pixel
