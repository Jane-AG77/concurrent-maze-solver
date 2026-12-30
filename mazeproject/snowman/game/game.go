package game

import (
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text"
	"golang.org/x/image/font/basicfont"
)

// Screen and Game Settings
const (
	ScreenWidth  = 600
	ScreenHeight = 400
	maxAttempts  = 6 // Adjusted to allow full snowman to be drawn progressively
)

func dictionary(fileName string) string {
	data, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Please try again using a different file.")
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	rand.Seed(time.Now().UnixNano())
	return lines[rand.Intn(len(lines))]
}

// Game struct contains game state
// Word: the target word to guess
// GuessedWord: current guessed state of the word
// Attempts: number of incorrect guesses
// UsedLetters: tracks guessed letters
// Input: stores the latest user input
// GameOver: indicates if the game has ended
// Win: indicates if the player has won
// ErrorMessage: stores any error messages for the user
type Game struct {
	Word         string
	GuessedWord  []rune
	Attempts     int
	UsedLetters  map[rune]bool
	Input        string
	GameOver     bool
	Win          bool
	ErrorMessage string
}

// NewGame initializes a new game instance
func NewGame(myWord string) *Game {
	word := myWord
	runes := []rune(myWord)
	hiddenWord := make([]rune, len(runes))
	// Update to not reveal apostrophes, hyphens, or backslashes
	for i, char := range runes {
		if char == '\'' || char == '-' {
			hiddenWord[i] = '_' // Treat apostrophes and hyphens as hidden characters
		} else {
			hiddenWord[i] = '_'
		}
	}

	return &Game{
		Word:         word,
		GuessedWord:  hiddenWord,
		Attempts:     0,
		UsedLetters:  make(map[rune]bool),
		Input:        "",
		GameOver:     false,
		Win:          false,
		ErrorMessage: "",
	}
}

func (g *Game) Update() error {
	// Always handle button clicks, regardless of game state
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		if x >= ScreenWidth-80 && y >= ScreenHeight-40 {
			os.Exit(0) // Exit the game
		}
		if x >= ScreenWidth-160 && x < ScreenWidth-80 && y >= ScreenHeight-40 {
			newWord := dictionary("dictionary.txt")
			*g = *NewGame(newWord) // Restart the game
			return nil
		}
	}

	// Only process game inputs if the game is not over
	if !g.GameOver {
		for _, key := range inpututil.AppendJustPressedKeys(nil) {
				

			if (key >= ebiten.KeyA && key <= ebiten.KeyZ) || key == ebiten.KeyApostrophe || key == ebiten.KeyMinus {
				g.Input = ""
				g.ErrorMessage = ""
				if key == ebiten.KeyApostrophe {
					g.Input += "'" // Append apostrophe

				} else if key == ebiten.KeyMinus {
					g.Input += "-" // Append hyphen

				} else {
					g.Input = strings.ToLower(key.String())
				}
			}

			if ebiten.IsKeyPressed(ebiten.KeyShift) {
				for _, key := range inpututil.AppendJustPressedKeys(nil) {
					if (key >= ebiten.KeyA && key <= ebiten.KeyZ) || key == ebiten.KeyApostrophe || key == ebiten.KeyMinus {
						//g.Input = string(key.String()[0])
						g.Input = key.String()
					}
				}
			}

			if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
				g.ProcessGuess()
			}

			if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
				g.Input = ""
				g.ErrorMessage = ""
			}

		}

	}
	return nil

}

// ProcessGuess validates and processes user input
func (g *Game) ProcessGuess() {
	if len(g.Input) == 0 || g.GameOver {
		return
	}

	// Validate input: Only accept letters (A-Z or a-z), apostrophes, and hyphens
	inputRune := rune(g.Input[0])
	if !(inputRune >= 'a' && inputRune <= 'z' || inputRune >= 'A' && inputRune <= 'Z' || inputRune == '\'' || inputRune == '-') {
		g.ErrorMessage = "Please enter a valid letter, apostrophe, or hyphen!"
		return
	}

	// Convert the input to lowercase to handle case-insensitive matching
	lowerLetter := rune(strings.ToLower(g.Input)[0])

	// Check if letter has already been guessed
	if g.UsedLetters[lowerLetter] {
		g.ErrorMessage = "You already guessed that letter!"
		return
	}

	g.UsedLetters[lowerLetter] = true
	g.ErrorMessage = ""
	found := false

	// Check if letter exists in the word (case insensitive comparison)
	for i, char := range g.Word {
		if strings.ToLower(string(char)) == strings.ToLower(string(inputRune)) {
			g.GuessedWord[i] = char
			found = true
		}
	}

	// Check separately for hyphen
	if inputRune == '-' {
		for i, char := range g.Word {
			if char == '-' {
				g.GuessedWord[i] = char
				found = true
			}
		}
	}

	// Check separately for apostrophe
	if inputRune == '\'' {
		for i, char := range g.Word {
			if char == '\'' {
				g.GuessedWord[i] = char
				found = true
			}
		}
	}

	// Increase attempt count for incorrect guess
	if !found { // && !(inputRune == '\'' || inputRune == '-') {
		g.Attempts++
	}

	// Check win/loss conditions
	if !strings.Contains(string(g.GuessedWord), "_") {
		g.GameOver = true
		g.Win = true
		go g.ExitGame()
	} else if g.Attempts >= maxAttempts {
		g.GameOver = true
		go g.ExitGame()
	}

	g.Input = "" // Reset input field
}

// ExitGame handles post-game logic and output
func (g *Game) ExitGame() {
	if g.Win {
		fmt.Println("YOU WIN!")
	} else {
		fmt.Println("GAME OVER! The word was:", g.Word)
	}
}

// Draw renders the game state onto the screen
func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{173, 216, 230, 255}) // Light blue background
	g.DrawSnowman(screen)

	// Collect and sort used letters for display
	usedLetters := []string{}
	for letter := range g.UsedLetters {
		usedLetters = append(usedLetters, string(letter))
	}
	sort.Strings(usedLetters)
	usedLettersStr := strings.Join(usedLetters, ", ")

	// Display game information
	msg := fmt.Sprintf("Word: %s\nAttempts Left: %d\nLetters Guessed: %s\nInput: %s\n\n%s\n",
		string(g.GuessedWord), maxAttempts-g.Attempts, usedLettersStr, g.Input, g.ErrorMessage)

	// Draw input as is (no need to change to lowercase)

	text.Draw(screen, msg, basicfont.Face7x13, 20, 50, color.Black)

	// Draw exit button
	ebitenutil.DrawRect(screen, float64(ScreenWidth-80), float64(ScreenHeight-40), 70, 30, color.RGBA{200, 0, 0, 255})
	text.Draw(screen, "EXIT", basicfont.Face7x13, ScreenWidth-60, ScreenHeight-20, color.White)

	// Draw new game button
	ebitenutil.DrawRect(screen, float64(ScreenWidth-160), float64(ScreenHeight-40), 70, 30, color.RGBA{0, 200, 0, 255})
	text.Draw(screen, "NEW", basicfont.Face7x13, ScreenWidth-140, ScreenHeight-20, color.White)
}

// DrawSnowman renders the snowman based on incorrect attempts
func (g *Game) DrawSnowman(screen *ebiten.Image) {
	x, y := 300, 250
	black := color.Black
	white := color.White

	if g.Attempts >= 1 {
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70), 35, black) // Outline
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70), 33, white) // Bottom circle
	}
	if g.Attempts >= 2 {
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30), 30, black) // Outline
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30), 28, white) // Middle circle
	}
	if g.Attempts >= 3 {
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30-25-30), 25, black) // Outline
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30-25-30), 23, white) // Top circle
	}
	if g.Attempts >= 4 {
		ebitenutil.DrawLine(screen, float64(x-30), float64(y+70-35-30), float64(x-50), float64(y+70-35-30-15), black) // Left Arm
	}
	if g.Attempts >= 5 {
		ebitenutil.DrawLine(screen, float64(x+30), float64(y+70-35-30), float64(x+50), float64(y+70-35-30-15), black) // Right Arm
	}
	if g.Attempts >= 6 {
		// All remaining parts are drawn once 6 attempts are reached
		// Top Hat
		ebitenutil.DrawRect(screen, float64(x-10), float64(y+70-35-30-25-30-25-20), 20, 20, black)    // Top Hat vertical piece
		ebitenutil.DrawRect(screen, float64(x-20), float64(y+70-35-30-25-30-25-20+10), 40, 10, black) // Top Hat horizontal slab

		// Eyes
		ebitenutil.DrawCircle(screen, float64(x-5), float64(y+70-35-30-25-30-10), 2, black) // Left Eye
		ebitenutil.DrawCircle(screen, float64(x+5), float64(y+70-35-30-25-30-10), 2, black) // Right Eye

		// Mouth
		ebitenutil.DrawLine(screen, float64(x-5), float64(y+70-35-30-25-30+5), float64(x+5), float64(y+70-35-30-25-30+5), black) // Mouth

		// Buttons
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30-10), 2, black) // First Button
		ebitenutil.DrawCircle(screen, float64(x), float64(y+70-35-30), 2, black)    // Second Button
	}
}

// Layout defines the screen size
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}
