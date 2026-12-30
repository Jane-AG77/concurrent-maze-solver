package box

import (
    "github.com/hajimehoshi/ebiten/v2"
    "github.com/hajimehoshi/ebiten/v2/ebitenutil"
    "image/color"
)

const (
    ScreenWidth  = 600
	ScreenHeight = 400
)

// Box represents a single cell in the maze
type Box struct {
	//make a box
    X, Y      int //where to draw the box
    Length    int //how big the box is
    //these variables indicate whether there is a wall
    //if it equals 0, there is a wall
    //if it equals 1, the wall is solid (an edge)
    //if it equals 2, there is no wall
    WallLeft  int 
    WallRight int
    WallAbove  int
    WallBelow  int

    Visited  bool //whether the box has been visited
    //the box's position in the grid
    I int
    J int

    Exit bool //if the box is an exit
    //these variables    indicate whether or not to draw red trace lines
    GoLeft bool
    GoRight bool
    GoUp bool
    GoDown bool
}

func (b *Box) Draw(screen *ebiten.Image){
    black := color.Black
    red := color.RGBA{255, 0, 0, 255}
    //draw box if variable for the edge is less than 2
    if(b.WallLeft < 2){
            ebitenutil.DrawLine(screen, float64(b.X), float64(b.Y), float64(b.X), float64(b.Y + b.Length), black) 
    }
    if(b.WallRight < 2){
        ebitenutil.DrawLine(screen, float64(b.X + b.Length), float64(b.Y), float64(b.X + b.Length), float64(b.Y + b.Length), black)
    }
    if(b.WallAbove < 2){
        ebitenutil.DrawLine(screen, float64(b.X), float64(b.Y), float64(b.X + b.Length), float64(b.Y), black)
    }
    if(b.WallBelow < 2){
        ebitenutil.DrawLine(screen, float64(b.X), float64(b.Y + b.Length), float64(b.X + b.Length), float64(b.Y + b.Length), black)
    }
    // draw red lines that illustrate path
    if(b.GoLeft){
        ebitenutil.DrawLine(screen, float64(b.X), float64(b.Y + (b.Length / 2)), float64(b.X + (b.Length / 2)), float64(b.Y + (b.Length / 2)), red)
    }
    if(b.GoRight){
        ebitenutil.DrawLine(screen, float64((b.X) + (b.Length / 2)), float64(b.Y + (b.Length / 2)), float64(b.X + (b.Length)), float64(b.Y + (b.Length / 2)), red)
    }
    if(b.GoUp){
        ebitenutil.DrawLine(screen, float64(b.X + (b.Length / 2)), float64(b.Y), float64(b.X + (b.Length / 2)), float64(b.Y + (b.Length/ 2)), red)
    }
    if(b.GoDown){
        ebitenutil.DrawLine(screen, float64(b.X + (b.Length / 2)), float64(b.Y + (b.Length / 2)), float64(b.X + (b.Length / 2)), float64(b.Y + (b.Length)), red)
    }
    
}

//visit a box
func (b *Box) Visit(){
    b.Visited = true;
}

//remove line by setting value to 2
func (b *Box) Above(){
    b.WallAbove = 2
}

func (b *Box) Below(){
    b.WallBelow = 2
}

func (b *Box) Right(){
    b.WallRight = 2
}

func (b *Box) Left(){
    b.WallLeft = 2
}

//declare line solid -- an edge
func (b *Box) SAbove(){
    b.WallAbove = 1
}

func (b *Box) SBelow(){
    b.WallBelow = 1
}

func (b *Box) SRight(){
    b.WallRight = 1
}

func (b *Box) SLeft(){
    b.WallLeft = 1
}

//return functions
func (b *Box) RetWallAbove() int{
    return b.WallAbove
}
func (b *Box) RetWallBelow() int{
    return b.WallBelow
}
func (b *Box) RetWallRight() int{
    return b.WallRight
}
func (b *Box) RetWallLeft() int{
    return b.WallLeft
}
func (b *Box) RetVisited() bool{
    return b.Visited
}
func (b *Box) RetExit() bool{
    return b.Exit
}
func (b *Box) RetGoLeft() bool{
    return b.GoLeft
}
func (b *Box) RetGoRight() bool{
    return b.GoRight
}
func (b *Box) RetGoUp() bool{
    return b.GoUp
}
func (b *Box) RetGoDown() bool{
    return b.GoDown
}

//changing red lines 
func(b *Box) ChangeGoLeft() {
    if b.GoLeft == true {
        b.GoLeft = false
    } else {
        b.GoLeft = true
    }
}
func(b *Box) ChangeGoRight() {
    if b.GoRight == true {
        b.GoRight = false
    } else {
        b.GoRight = true
    }
}
func(b *Box) ChangeGoUp() {
    if b.GoUp == true {
        b.GoUp = false
    } else {
        b.GoUp = true
    }
}
func(b *Box) ChangeGoDown() {
    if b.GoDown == true {
        b.GoDown = false
    } else {
        b.GoDown = true
    }
}

//reset a box
func (b *Box) Reset(){
    b.Visited = false
    b.GoDown = false
    b.GoUp = false
    b.GoLeft = false
    b.GoRight = false
}

//set a box to look like another box
func (b *Box) SetOld(oldWL int, oldWR int, oldWU int, oldWB int, oldExit bool){
    b.WallLeft = oldWL
    b.WallRight = oldWR
    b.WallAbove = oldWU
    b.WallBelow = oldWB
    b.Exit = oldExit
}
