package main

import (
	"encoding/json"
	"fmt"
	"embed"  // Make sure embed is imported
	"image/color"
	"log"
	"strings"
	"time"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"mazeproject/maze"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"github.com/hajimehoshi/ebiten/v2/text"
)

//go:embed assets/Roboto-Regular.ttf
var fontData embed.FS


// This is the default debug font. You can replace it with a TTF-loaded font later.
var largeFont font.Face

func init() {
	ttfBytes, err := fontData.ReadFile("assets/Roboto-Regular.ttf")
	if err != nil {
		log.Fatal("failed to read font file:", err)
	}

	ttf, err := opentype.Parse(ttfBytes)
	if err != nil {
		log.Fatal("failed to parse font:", err)
	}
	largeFont, err = opentype.NewFace(ttf, &opentype.FaceOptions{
		Size:    24,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal("failed to create font face:", err)
	}
}



type Button struct {
	X, Y, W, H int
	Label      string
	OnClick    func()
	Hovered    bool
}



func (b *Button) Draw(screen *ebiten.Image) {
	var col color.Color
	if b.Hovered {
		col = color.RGBA{150, 150, 255, 255}
	} else {
		col = color.RGBA{100, 100, 255, 255}
	}
	ebitenutil.DrawRect(screen, float64(b.X), float64(b.Y), float64(b.W), float64(b.H), col)
	text.Draw(screen, b.Label, largeFont, b.X+10, b.Y+28, color.Black)
}


func (b *Button) IsHovered(x, y int) bool {
	return x >= b.X && x <= b.X+b.W && y >= b.Y && y <= b.Y+b.H
}

type Dropdown struct {
	X, Y, W, H int
	Options    []string
	Selected   int
	Expanded   bool
}


func (d *Dropdown) Draw(screen *ebiten.Image) {
	ebitenutil.DrawRect(screen, float64(d.X), float64(d.Y), float64(d.W), float64(d.H), color.RGBA{180, 180, 180, 255})
	text.Draw(screen, d.Options[d.Selected], largeFont, d.X+8, d.Y+28, color.Black)

	if d.Expanded {
		for i, option := range d.Options {
			optY := d.Y + d.H*(i+1)
			ebitenutil.DrawRect(screen, float64(d.X), float64(optY), float64(d.W), float64(d.H), color.RGBA{220, 220, 220, 255})
			text.Draw(screen, option, largeFont, d.X+8, optY+28, color.Black)
		}
	}
}


func (d *Dropdown) HandleClick(mx, my int) {
	if mx >= d.X && mx <= d.X+d.W {
		if my >= d.Y && my <= d.Y+d.H {
			d.Expanded = !d.Expanded
			return
		}
		if d.Expanded {
			for i := range d.Options {
				optY := d.Y + d.H*(i+1)
				if my >= optY && my <= optY+d.H {
					d.Selected = i
					d.Expanded = false
					break
				}
			}
		}
	} else {
		d.Expanded = false
	}
}

type Game struct {
	MazeA            *maze.Maze
	MazeB            *maze.Maze
	MazeState        []byte
	Buttons          []*Button
	Dropdowns        [2]*Dropdown
	result           string
	prevMousePressed bool
	mouseJustClicked bool
	stopChannel chan struct{}

}

func NewGame() *Game {
	g := &Game{}
	g.GenerateMaze()

	g.Dropdowns[0] = &Dropdown{X: 80, Y: 280, W: 120, H: 40, Options: []string{"BFS", "DFS", "RANDOM"}, Selected: 0}
	g.Dropdowns[1] = &Dropdown{X: 320, Y: 280, W: 120, H: 40, Options: []string{"BFS", "DFS", "RANDOM"}, Selected: 0}
	
	

// Update Button definitions
// Change Y from 580 → 500
g.Buttons = []*Button{
{X: 290, Y: 560, W: 120, H: 30, Label: "Generate", OnClick: func() { g.GenerateMaze() }},
{X: 420, Y: 560, W: 100, H: 30, Label: "Restart", OnClick: func() { g.RestartMaze() }},
{X: 530, Y: 560, W: 100, H: 30, Label: "Race", OnClick: func() { g.RaceSolvers() }},

}



	return g
}

func (g *Game) GenerateMaze() {

	mA := maze.NewMaze(0, 0)
	mA.Set()
    mB := maze.NewMaze(0, 0)
	mB.SetAgain(mA)

	g.MazeA = mA
	g.MazeB = mB

	data, err := json.Marshal(mA)
	if err != nil {
		log.Println("Save error:", err)
	} else {
		g.MazeState = data
	}
	g.result = ""
}

func (g *Game) RestartMaze() {
	// Stop any running solvers
	if g.stopChannel != nil {
		close(g.stopChannel)
	}
	g.stopChannel = make(chan struct{}) // New channel for future use

	if g.MazeState != nil {
		var mA maze.Maze
		if err := json.Unmarshal(g.MazeState, &mA); err != nil {
			log.Println("Load error:", err)
			return
		}
		mB := maze.NewMaze(0, 0)
		mB.SetAgain(&mA)

		g.MazeA = &mA
		g.MazeB = mB
	}
	g.result = ""
}



func (g *Game) RaceSolvers() {
	// Cancel previous race
	if g.stopChannel != nil {
		close(g.stopChannel)
	}
	g.stopChannel = make(chan struct{}) // New cancel signal

	results := make(chan string, 2)

	go func() {
		start := time.Now()
		SimulateSolver(g.MazeA, g.Dropdowns[0].Options[g.Dropdowns[0].Selected], g.stopChannel)
		elapsed := time.Since(start)
		results <- fmt.Sprintf("Maze A: %v", elapsed)
	}()

	go func() {
		start := time.Now()
		SimulateSolver(g.MazeB, g.Dropdowns[1].Options[g.Dropdowns[1].Selected], g.stopChannel)
		elapsed := time.Since(start)
		results <- fmt.Sprintf("Maze B: %v", elapsed)
	}()

	go func() {
		a := <-results
		b := <-results
		g.result = "1st Place is " + a + "\n2nd Place is " + b
	}()
}


func SimulateSolver(m *maze.Maze, method string, stop <-chan struct{}) {
	log.Printf("Solving using %s...", strings.ToUpper(method))

	done := make(chan struct{})
	go func() {
		switch strings.ToUpper(method) {
		case "DFS":
			m.DFS()
		case "BFS":
			m.BFS()
		case "RANDOM":
			m.Random()
		default:
			log.Printf("Unknown method: %s", method)
		}
		done <- struct{}{}
	}()

	select {
	case <-done:
		// Solver completed
	case <-stop:
		// Cancelled, skip result
		log.Println("Solver cancelled")
	}
}


func randInt(min, max int) int {
	return min + int(time.Now().UnixNano())%(max-min+1)
}

func (g *Game) Update() error {
	x, y := ebiten.CursorPosition()
	mousePressed := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	g.mouseJustClicked = mousePressed && !g.prevMousePressed

	if g.mouseJustClicked {
		for _, d := range g.Dropdowns {
			d.HandleClick(x, y)
		}
		for _, b := range g.Buttons {
			if b.IsHovered(x, y) {
				b.OnClick()
			}
		}
	}

	for _, b := range g.Buttons {
		b.Hovered = b.IsHovered(x, y)
	}

	g.prevMousePressed = mousePressed
	return nil
}
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{230, 220, 250, 255}) // light purple background

	// Title - Centered at top
	title := "Maze Race Solver"
	titleWidth := len(title) * 12 // Approximate width per char
	text.Draw(screen, title, largeFont, (1000-titleWidth)/2, 40, color.Black)

	// Layout setup
	mazeWidth := g.MazeA.Width()
	mazeHeight := g.MazeA.Height()
	padding := 40
	totalMazeWidth := mazeWidth*2 + padding
	startX := (1000 - totalMazeWidth) / 2
	startY := 100

	// Maze A Title 
	mazeATitle := "Maze A"
	mazeATitleWidth := len(mazeATitle) * 12 // Approximate width per char
	text.Draw(screen, mazeATitle, largeFont, startX+mazeWidth/2- mazeATitleWidth/2, startY-20, color.Black)

	// Maze A
	subA := ebiten.NewImage(mazeWidth, mazeHeight)
	g.MazeA.Draw(subA)
	opA := &ebiten.DrawImageOptions{}
	opA.GeoM.Translate(float64(startX), float64(startY))
	screen.DrawImage(subA, opA)

	// Maze B Title
	mazeBTitle := "Maze B"
	mazeBTitleWidth := len(mazeBTitle) * 12 // Approximate width per char
	text.Draw(screen, mazeBTitle, largeFont, startX+mazeWidth+padding+mazeWidth/2 - mazeBTitleWidth/2, startY-20, color.Black)

	// Maze B
	subB := ebiten.NewImage(mazeWidth, mazeHeight)
	g.MazeB.Draw(subB)
	opB := &ebiten.DrawImageOptions{}
	opB.GeoM.Translate(float64(startX+mazeWidth+padding), float64(startY))
	screen.DrawImage(subB, opB)

	// Dropdowns - outside edges of each maze
	g.Dropdowns[0].X = startX - g.Dropdowns[0].W - 20
	g.Dropdowns[0].Y = startY + mazeHeight/2 - g.Dropdowns[0].H/2
	g.Dropdowns[0].Draw(screen)

	g.Dropdowns[1].X = startX + mazeWidth*2 + padding + 20
	g.Dropdowns[1].Y = startY + mazeHeight/2 - g.Dropdowns[1].H/2
	g.Dropdowns[1].Draw(screen)

	// Race result - Centered below both mazes
	resultY := startY + mazeHeight + 40
	resultWidth := len(g.result) * 10 // Rough width estimate
	text.Draw(screen, g.result, largeFont, resultWidth/2, resultY, color.Black)

	// Buttons - Centered and moved lower
	buttonSpacing := 20
	buttonWidth := 120
	totalButtonWidth := len(g.Buttons)*buttonWidth + (len(g.Buttons)-1)*buttonSpacing
	buttonStartX := (1000 - totalButtonWidth) / 2
	buttonY := resultY + 65

	for i, b := range g.Buttons {
		b.W = buttonWidth
		b.H = 40
		b.X = buttonStartX + i*(buttonWidth+buttonSpacing)
		b.Y = buttonY
		b.Draw(screen)
	}

	// Instructions box - larger and centered
	iboxW, iboxH := 600, 165
	iboxX := (1000 - iboxW) / 2
	iboxY := buttonY + 60
	ebitenutil.DrawRect(screen, float64(iboxX), float64(iboxY), float64(iboxW), float64(iboxH), color.RGBA{100, 100, 255, 255})

	instructions := []string{
		"Instructions:",
		"- New Maze: Generate a fresh random maze",
		"- Replay Maze: Restart current paths",
		"- Race: Watch solvers compete live",
		"- Use dropdowns to choose BFS / DFS / Random",
	}
	for i, line := range instructions {
		text.Draw(screen, line, largeFont, iboxX+20, iboxY+30+i*30, color.Black)
	}
}





func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 1000, 640
}

func main() {
	ebiten.SetWindowSize(1000, 640)
	ebiten.SetWindowTitle("Maze Race Viewer")

	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
