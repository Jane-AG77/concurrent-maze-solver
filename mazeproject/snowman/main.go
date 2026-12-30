package main

import (
    "log"
    "snowman/game" // Correct import
    "os"
    "fmt"
    "math/rand"
    "time"
    "github.com/hajimehoshi/ebiten/v2"
    "strings"
)

func dictionary(fileName string) (word string){
    data, err := os.ReadFile(fileName)
    if err != nil{
        fmt.Printf("Please try again using a different file.")
    }
    wordFound := false
    content := string(data)
	lines := strings.Split(content, "\n")
    length := len(lines)
    rand.Seed(time.Now().UnixNano())
    myIndex := rand.Intn(length)
    for wordFound == false{
        if (len([]rune(lines[myIndex])) < 1){
            myIndex = rand.Intn(length)
        } else {
            wordFound = true;
        }
    }
    word = lines[myIndex];
    word = word[0:len(word) - 1]
    return
}


func main() {
    var myWord string = ""

    ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight) // Access constants via package name
    ebiten.SetWindowTitle("Snowman Game")
    myWord = dictionary("dictionary.txt")
    g := game.NewGame(myWord)
    ebiten.SetWindowSize(game.ScreenWidth, game.ScreenHeight) // Access constants via package name
    ebiten.SetWindowTitle("Snowman Game")
    if err := ebiten.RunGame(g); err != nil {
        log.Fatal(err)
    }
        
}
