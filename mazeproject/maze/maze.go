package maze

import (
    "fmt"
    "image/color"
    "math/rand"
    "mazeproject/box"
    "time"
    "github.com/hajimehoshi/ebiten/v2"
)

type Maze struct {
    Boxes    [][]box.Box //array of boxes
    Rows     int //number of rows
    Cols     int //number of columns
    Entrance int //where the entrance is
    Exit     int //where the exit is
}

func (m *Maze) Update() error {
    return nil
}

//function to draw a maze, loops through all boxes and draws them
func (m *Maze) Draw(screen *ebiten.Image) {
    screen.Fill(color.RGBA{214, 216, 230, 255})
    for i := 0; i < m.Rows; i++ {
        for j := 0; j < m.Cols; j++ {
            m.Boxes[i][j].Draw(screen)
        }
    }
}

func (m *Maze) Layout(outsideWidth, outsideHeight int) (int, int) {
    // Return the dynamically calculated width and height
    return m.Width(), m.Height()
}

//return functions
func (m *Maze) Width() int {
    return m.Cols * 20 // Assuming each box is 20 pixels wide
}

func (m *Maze) Height() int {
    return m.Rows * 20 // Assuming each box is 20 pixels tall
}

func delay(duration time.Duration) {
    start := time.Now()
    for time.Since(start) < duration {
        // Busy-wait loop
    }
    fmt.Println("Resuming execution after delay.")
}

func (m *Maze) DFS() {
    //create random seed
    rand.Seed(time.Now().UnixNano())

    //set all Boxes back to normal
    for i := 0; i < m.Rows; i++ {
        for j := 0; j < m.Cols; j++ {
            m.Boxes[i][j].Reset()
        }
    }

    //create the stack with a size of the grid
    stack := make([]box.Box, m.Rows*m.Cols)

    //set maze basics 
    stackCurrent := 0 //stack starts at 0
    stack[0] = m.Boxes[m.Entrance][0] //put the entrance at the start
    m.Boxes[m.Entrance][0].Visit() //visit entrance
    m.Boxes[m.Entrance][0].ChangeGoUp() //draw up line in entrance
    picked := false //whether or not a decision has been made about current box
    myCounterr := 0 //number of boxes visited

    //loop to be executed while exit box has not been visited
    for !m.Boxes[m.Exit][m.Rows-1].RetVisited() {

        //reset picked to false
        picked = false 

        //if there isn't a line below and the box below hasn't been visited, go there
        if (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallBelow()) > 1 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].RetVisited()) {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown() //draw red line downwards
                stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1] //add box below to stack
                delay(100* time.Millisecond) //delay
                stackCurrent = stackCurrent + 1 //add 1 to stack
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp() //draw red line upwards in box below
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit box below
                picked = true //choice has been made
            }
        }

        if !picked {
            //if there isn't a line to the right and the left, and the boxes to the left and right haven't been visited, enter loop
            if stack[stackCurrent].I > 0 && stack[stackCurrent].I < m.Rows-1 && m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallRight() > 1 && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallLeft() > 1) {
                if !(m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].RetVisited()) && !(m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].RetVisited()) {
                    randVal := rand.Intn(2) //pick random value
                    if randVal == 0 { //if value is 0, go left
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft() //draw red line left
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J] //update next spot in stack
                        delay(100* time.Millisecond) //delay
                        stackCurrent = stackCurrent + 1 //update stackCurrent
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight() //draw line to the right in new box
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit new box
                        picked = true
                    } else { //otherwise, go right
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()  //draw red line right
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J] //update next spot in stack
                        delay(100* time.Millisecond) //delay
                        stackCurrent = stackCurrent + 1 //update stackCurrent
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft() //draw line to the left in new box
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit new box
                        picked = true
                    }
                }
            }
            //if left box can be picked choose it
            if (stack[stackCurrent].I > 0) && !picked && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallLeft() > 1) {
                if !(m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].RetVisited()) {
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft() //draw red line to the left
                    stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J] //update next spot in stack
                    delay(100* time.Millisecond) //delay
                    stackCurrent = stackCurrent + 1 //update stackCurrent
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight() //draw line to the right in new box
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit new box
                    picked = true
                }
            }
            //if right box can be picked choose it
            if (stack[stackCurrent].I < m.Rows-1) && !picked && m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallRight() > 1 {
                if !(m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].RetVisited()) {
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight() //draw red line to the right
                    stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J] //update next spot in stack
                    delay(100* time.Millisecond) //delay
                    stackCurrent = stackCurrent + 1 //update stackCurrent 
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft() //draw line to the left in new box
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit new box
                    picked = true
                }
            }

        }

        //if above box can be picked choose it
        if !picked && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallAbove() > 1) && stack[stackCurrent].J > 0 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].RetVisited()) {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp() //draw line up
                stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1] //update next spot in stack
                delay(100* time.Millisecond) //delay
                stackCurrent = stackCurrent + 1 //update stackCurrent
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown() //draw line down in new box
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit() //visit new box
                picked = true
            }
        }

        //otherwise remove one box from the stack and edit red line
        if !picked {
            if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoDown() { 
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].ChangeGoUp()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoUp() && stack[stackCurrent].J > 0 {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].ChangeGoDown()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoLeft() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].ChangeGoRight()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoRight() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].ChangeGoLeft()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            }
        }
        myCounterr = myCounterr + 1
    }
    m.Boxes[m.Exit][m.Rows-1].ChangeGoDown() //draw the line to go down in last box
}

// BFS solving method
func (m *Maze) BFS() {
    //reset Boxes
    rand.Seed(time.Now().UnixNano())
    for i := 0; i < m.Rows; i++ {
        
        for j := 0; j < m.Cols; j++ {
            m.Boxes[i][j].Reset()
        }
    }

    stack := make([]box.Box, m.Rows*m.Cols)
    //set maze basics
    stackCurrent := 0
    stack[0] = m.Boxes[m.Entrance][0]
    m.Boxes[m.Entrance][0].Visit()
    m.Boxes[m.Entrance][0].ChangeGoUp()
    picked := false
    myCounterr := 0

    //while exit box is not visited execute loop
    for !m.Boxes[m.Exit][m.Rows-1].RetVisited() {
        picked = false
        if !picked {
            //if Boxes to the right and left can be picked, choose one randomly
            if stack[stackCurrent].I > 0 && stack[stackCurrent].I < m.Rows-1 && m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallRight() > 1 && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallLeft() > 1) {
                if !(m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].RetVisited()) && !(m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].RetVisited()) {
                    randVal := rand.Intn(2)
                    fmt.Print(randVal)
                    if randVal == 0 {
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J]
                        delay(100* time.Millisecond)
                        stackCurrent = stackCurrent + 1
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                        picked = true
                    } else {
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J]
                        delay(100* time.Millisecond)
                        stackCurrent = stackCurrent + 1
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                        picked = true
                    }
                }
            }
            //if the left box can be chosen pick it
            if (stack[stackCurrent].I > 0) && !picked && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallLeft() > 1) {
                if !(m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].RetVisited()) {
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                    stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J]
                    delay(100* time.Millisecond)
                    stackCurrent = stackCurrent + 1
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                    picked = true
                }
            }
            //if the right wall can be chosen, pick it
            if (stack[stackCurrent].I < m.Rows-1) && !picked && m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallRight() > 1 {
                if !(m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].RetVisited()) {
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                    stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J]
                    delay(100* time.Millisecond)
                    stackCurrent = stackCurrent + 1
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                    m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                    picked = true
                }
            }
        }
        if !picked {
            //if above and below Boxes can be picked choose one at random
            if stack[stackCurrent].J > 0 && stack[stackCurrent].J < m.Cols-1 && m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallAbove() > 1 && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallBelow() > 1) {
                if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent-1].J].RetVisited()) && !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].RetVisited()) {
                    randVal := rand.Intn(2)
                    if randVal == 0 {
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1]
                        delay(100* time.Millisecond)
                        stackCurrent = stackCurrent + 1
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                        picked = true
                    } else {
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                        stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1]
                        delay(100* time.Millisecond)
                        stackCurrent = stackCurrent + 1
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                        m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                        picked = true
                    }
                }
            }
        }
        //if box below can be picked, choose it
        if !picked && stack[stackCurrent].J < m.Rows-1 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].RetVisited()) && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallBelow() > 1) {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1]
                delay(100* time.Millisecond)
                stackCurrent = stackCurrent + 1
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                picked = true
            }
        }
        //if box avoe can be picked, choose it
        if !picked && (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallAbove() > 1) && stack[stackCurrent].J > 0 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].RetVisited()) {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1]
                delay(100* time.Millisecond)
                stackCurrent = stackCurrent + 1
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
                picked = true
            }
        }
        if !picked {
            //otherwise, remove a box from the stack
            if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoDown() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].ChangeGoUp()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoUp() && stack[stackCurrent].J > 0 {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].ChangeGoDown()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoLeft() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].ChangeGoRight()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoRight() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].ChangeGoLeft()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
            }
        }
        myCounterr = myCounterr + 1
    }
    m.Boxes[m.Exit][m.Rows-1].ChangeGoDown()
    fmt.Println(myCounterr)
}

// Random solving method
func (m *Maze) Random() {
    //reset Boxes
    rand.Seed(time.Now().UnixNano())
    for i := 0; i < m.Rows; i++ {
        for j := 0; j < m.Cols; j++ {
            m.Boxes[i][j].Reset()
        }
    }
    //set variables and set up array of Boxes

    stack := make([]box.Box, m.Rows*m.Cols)
    //set up maze basics
    stackCurrent := 0
    stack[0] = m.Boxes[m.Entrance][0]
    m.Boxes[m.Entrance][0].Visit()
    m.Boxes[m.Entrance][0].ChangeGoUp()
    picked := false
    myCounterr := 0
    numOptions := 0
    options := make([]string, 4)
    options[0] = "none"
    options[1] = "none"
    options[2] = "none"
    options[3] = "none"
    choice := "none"
    randVal := 0
    //while exit box has not been visited
    for !(m.Boxes[m.Exit][m.Rows-1].RetVisited()) {
        numOptions = 0
        picked = false
        //determine how many options for moves are available
        if (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallAbove() > 1) && stack[stackCurrent].J > 0 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].RetVisited()) {
                options[numOptions] = "above"
                numOptions = numOptions + 1
            }
        }
        if (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallBelow() > 1) && stack[stackCurrent].J < m.Rows-1 {
            if !(m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].RetVisited()) {
                options[numOptions] = "below"
                numOptions = numOptions + 1
            }
        }
        if (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallLeft() > 1) && stack[stackCurrent].I > 0 {
            if !(m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].RetVisited()) {
                options[numOptions] = "left"
                numOptions = numOptions + 1
            }
        }
        if (m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetWallRight() > 1) && stack[stackCurrent].I < m.Cols-1 {
            if !(m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].RetVisited()) {
                options[numOptions] = "right"
                numOptions = numOptions + 1
            }
        }
        //if there are no options, remove a box from the stack
        if numOptions == 0 {
            if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoDown() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1].ChangeGoUp()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
                picked = true
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoUp() && stack[stackCurrent].J > 0 {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1].ChangeGoDown()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
                picked = true
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoLeft() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
                m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J].ChangeGoRight()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
                picked = true
            } else if m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].RetGoRight() {
                m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
                m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J].ChangeGoLeft()
                stackCurrent = stackCurrent - 1
                delay(100* time.Millisecond)
                picked = true
            }
        } else {
            //pick a random number depending on options
            if numOptions == 1 {
                choice = options[0]
            } else if numOptions == 2 {
                randVal = rand.Intn(2)
                choice = options[randVal]
            } else if numOptions == 3 {
                randVal = rand.Intn(3)
                choice = options[randVal]
            } else if numOptions == 4 {
                randVal = rand.Intn(4)
                choice = options[randVal]
            }
        }

        //choose direction based on random numbr
        if !picked && choice == "above" {
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
            stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J-1]
            delay(100* time.Millisecond)
            stackCurrent = stackCurrent + 1
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
            picked = true
        } else if !picked && choice == "below" {
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoDown()
            stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J+1]
            delay(100* time.Millisecond)
            stackCurrent = stackCurrent + 1
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoUp()
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
            picked = true
        } else if !picked && choice == "right" {
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
            stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I+1][stack[stackCurrent].J]
            delay(100* time.Millisecond)
            stackCurrent = stackCurrent + 1
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
            picked = true
        } else if !picked && choice == "left" {
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoLeft()
            stack[stackCurrent+1] = m.Boxes[stack[stackCurrent].I-1][stack[stackCurrent].J]
            delay(100* time.Millisecond)
            stackCurrent = stackCurrent + 1
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].ChangeGoRight()
            m.Boxes[stack[stackCurrent].I][stack[stackCurrent].J].Visit()
            picked = true
        }
        myCounterr = myCounterr + 1
    }
    m.Boxes[m.Exit][m.Rows-1].ChangeGoDown()
    //m.Draw(screen)
    fmt.Println(myCounterr)
    time.Sleep(time.Millisecond)
}

func (m *Maze) Set() {

    //set variables and fill in Boxes of array
    numNeeded := m.Cols * m.Rows
    rand.Seed(time.Now().UnixNano())
    //colsNum := rand.Intn(m.cols - 1)
    colsNum := rand.Intn(m.Cols - 1)
    m.Entrance = colsNum
    stack := make([]box.Box, numNeeded)

    counter := 0
    for counter < numNeeded {
        stack[counter] = m.Boxes[colsNum][0]
        counter = counter + 1
    }

    //set up maze basics
    stack[0].Above()
    m.Boxes[stack[0].I][stack[0].J].Above()
    m.Boxes[stack[0].I][stack[0].J].Visit()
    rand.Seed(time.Now().UnixNano())
    colsNum = rand.Intn(m.Cols)
    m.Exit = colsNum
    m.Boxes[colsNum][m.Rows-1].Below()
    m.Boxes[colsNum][m.Rows-1].RetExit()
    numDone := 1
    numStack := 0
    going := true
    val := 0
    counterrr := 0

    //while not all Boxes have been visited, execute loop
    for numDone < numNeeded {

        leftBool := false
        rightBool := false
        aboveBool := false
        belowBool := false

        //determine which Boxes are available
        if stack[numStack].I > 0 {
            leftBool = m.Boxes[stack[numStack].I-1][stack[numStack].J].RetVisited()
        }
        if stack[numStack].I < (m.Cols - 1) {
            rightBool = m.Boxes[stack[numStack].I+1][stack[numStack].J].RetVisited()
        }
        if stack[numStack].J < (m.Rows - 1) {
            belowBool = m.Boxes[stack[numStack].I][stack[numStack].J+1].RetVisited()
        }
        if stack[numStack].J > 0 {
            aboveBool = m.Boxes[stack[numStack].I][stack[numStack].J-1].RetVisited()
        }
        //if no available options take a box off the stack
        if (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallAbove() > 0 || aboveBool) && (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallBelow() > 0 || belowBool) && (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallLeft() > 0 || leftBool) && (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallRight() > 0 || rightBool) {
            numStack = numStack - 1

        } else {
            going = true
            for going {
                //pick random value and remove that wall
                rand.Seed(time.Now().UnixNano())
                val = rand.Intn(m.Cols)
                if (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallLeft() == 0) && (val == 0) {
                    if !(m.Boxes[stack[numStack].I-1][stack[numStack].J].RetVisited()) {
                        m.Boxes[stack[numStack].I][stack[numStack].J].Left()
                        m.Boxes[stack[numStack].I-1][stack[numStack].J].Right()
                        m.Boxes[stack[numStack].I-1][stack[numStack].J].Visit()
                        numStack = numStack + 1
                        numDone = numDone + 1
                        stack[numStack] = m.Boxes[stack[numStack-1].I-1][stack[numStack-1].J]
                        going = false
                    }
                } else if (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallRight() == 0) && (val == 1) {
                    if !(m.Boxes[stack[numStack].I+1][stack[numStack].J].RetVisited()) {
                        m.Boxes[stack[numStack].I][stack[numStack].J].Right()
                        m.Boxes[stack[numStack].I+1][stack[numStack].J].Left()
                        m.Boxes[stack[numStack].I+1][stack[numStack].J].Visit()
                        numStack = numStack + 1
                        numDone = numDone + 1
                        stack[numStack] = m.Boxes[stack[numStack-1].I+1][stack[numStack-1].J]
                        going = false
                    }
                } else if (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallAbove() == 0) && (val == 2) {
                    if !(m.Boxes[stack[numStack].I][stack[numStack].J-1].RetVisited()) {
                        m.Boxes[stack[numStack].I][stack[numStack].J].Above()
                        m.Boxes[stack[numStack].I][stack[numStack].J-1].Below()
                        m.Boxes[stack[numStack].I][stack[numStack].J-1].Visit()
                        numStack = numStack + 1
                        numDone = numDone + 1
                        stack[numStack] = m.Boxes[stack[numStack-1].I][stack[numStack-1].J-1]
                        going = false
                    }
                } else if (m.Boxes[stack[numStack].I][stack[numStack].J].RetWallBelow() == 0) && (val == 3) {
                    if !(m.Boxes[stack[numStack].I][stack[numStack].J+1].RetVisited()) {
                        m.Boxes[stack[numStack].I][stack[numStack].J].Below()
                        m.Boxes[stack[numStack].I][stack[numStack].J+1].Above()
                        m.Boxes[stack[numStack].I][stack[numStack].J+1].Visit()
                        numStack = numStack + 1
                        numDone = numDone + 1
                        stack[numStack] = m.Boxes[stack[numStack-1].I][stack[numStack-1].J+1]
                        going = false
                    }
                } else {
                    counterrr = counterrr + 1
                    if counterrr > 4000 {
                        going = false
                        numDone = numNeeded
                    }
                }
            }
        }
    }
}

func (m *Maze) SetAgain(oldM *Maze) {
    for i := 0; i < m.Rows; i++ {
        for j := 0; j < m.Cols; j++ {
            m.Boxes[i][j].SetOld(oldM.Boxes[i][j].RetWallLeft(), oldM.Boxes[i][j].RetWallRight(), oldM.Boxes[i][j].RetWallAbove(), oldM.Boxes[i][j].RetWallBelow(), oldM.Boxes[i][j].RetExit())
        }
    }
    m.Entrance = oldM.Entrance
    m.Exit = oldM.Exit
}

func NewMaze(xCoord int, yCoord int) *Maze {
    xstart := xCoord
    ystart := yCoord

    rows := 10
    cols := 10

    matrix := make([][]box.Box, rows)
    for i := range matrix {
        matrix[i] = make([]box.Box, cols)
    }

    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
            matrix[i][j] = box.Box{
                X:         xstart + 20*i,
                Y:         ystart + 20*j,
                Length:    20,
                WallLeft:  0,
                WallRight: 0,
                WallAbove: 0,
                WallBelow: 0,
                Visited:   false,
                I:         i,
                J:         j,
            }
            if j == 0 {
                matrix[i][j].SAbove()
            }
            if j == rows-1 {
                matrix[i][j].SBelow()
            }
            if i == 0 {
                matrix[i][j].SLeft()
            }
            if i == cols-1 {
                matrix[i][j].SRight()
            }
        }
    }

    return &Maze{
        Boxes:  matrix,
        Rows:   rows,
        Cols:   cols,
    }
}
