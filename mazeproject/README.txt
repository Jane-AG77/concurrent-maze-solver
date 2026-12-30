//README.txt

Common Project - Snowman:

1. dictionary.txt

Description: Contains a list of words that are used in the Snowman (Hangman-like) game. Each line represents a word that can be randomly selected for the game.

Originality: Copied

Modification Data: No modifications, purely a list of words (no code involved).

2. main.go

Description: The entry point of the Snowman game. This file initializes the game, sets up the window using Ebiten, and handles the main game loop. It includes the function to select a random word from dictionary.txt and starts the game.

Originality: Mostly original

Modification Data:

Lines added/modified: ~50 lines of original code

Explanation: The game logic and structure are original to the project. Minor adjustments were made to ensure proper function calling between main.go and game.go.

3. game.go

Description: Contains the game logic for the Snowman game. It defines the Game struct, which holds the game state, and includes methods for updating the game state, handling guesses, processing user input, and rendering the game. It also defines how the snowman figure is drawn based on incorrect guesses.

Originality: Original

Modification Data:

Lines added/modified: ~120 lines of original code

Explanation: The structure and logic, including handling the drawing of the snowman and managing game states, are fully original to the project.

4. go.mod

Description: Go module file that initializes the project and declares dependencies (like Ebiten).

Originality: Auto-generated with modifications

Modification Data:

Created using go mod init

Populated with dependencies using go get and go mod tidy

5. go.sum

Description: Contains cryptographic checksums for each module to ensure consistent builds.

Originality: Auto-generated

Modification Data:

Managed automatically by the Go toolchain.



Creative Project - Maze Race Viewer

Overview:
This is an interactive Go program built using the Ebiten game library that allows users to generate and visually compare different maze-solving algorithms—BFS (Breadth-First Search), DFS (Depth-First Search), and Random Walk. Users can generate a new maze, restart a previous maze, and watch two selected solvers race side-by-side to reach the end.

How to Run:

1. Make sure you have Go installed.

2. Run the following in your terminal:
    go mod tidy
    go run main.go
3. A window will open displaying two identical mazes. Use the dropdowns to select algorithms, and use the 
   buttons to generate new mazes, restart races, or watch solvers race live.

Dependencies:

Ebiten (2D game library)

golang.org/x/image/font for custom font rendering

Uses Go’s standard concurrency (go routines, chan) for algorithm racing

Project Files:

1. main.go

Description: The main entry point for the program. It initializes the Ebiten window, sets up the UI (buttons, dropdowns), and manages rendering and user interaction. It also runs solvers concurrently and handles real-time visualization.

Originality: Original

Modification Data:

Lines added/modified: ~150 lines of original code

Explanation: Custom-written logic to wire together UI, maze visualization, and concurrency.

2. mazeproject/maze.go

Description: Contains all maze logic, including the Maze struct, maze generation (Set function), and the BFS, DFS, and Random maze-solving algorithms.

Originality: Original with algorithm inspiration

Modification Data:

Lines added/modified: ~200 lines

Explanation: Maze generation and algorithm logic are original. Algorithm structure inspired by standard BFS/DFS but adapted for step-based execution.

3. mazeproject/box.go

Description: Defines the Box struct used to represent each cell in the maze. Handles the state (walls, visited, etc.) and rendering logic for each box.

Originality: Original

Modification Data:

Lines added/modified: ~100 lines

Explanation: Custom implementation to support visual maze representation and path tracing.


4. assets/Roboto-Regular.ttf

Description: Font file used for rendering readable text in the game UI via Ebiten’s text package.

Originality: Open-source font

Modification Data: No changes made to the file.

5. go.mod

Description: Go module file that initializes the project and declares dependencies (like Ebiten).

Originality: Auto-generated with modifications

Modification Data:

Created using go mod init

Populated with dependencies using go get and go mod tidy

6. go.sum

Description: Contains cryptographic checksums for each module to ensure consistent builds.

Originality: Auto-generated

Modification Data:

Managed automatically by the Go toolchain.



Controls:

Generate: Creates a brand-new maze.

Restart: Replays the current maze using the same structure.

Race: Starts a concurrent visual race between two solvers.

Dropdowns: Choose the algorithm used by each side (BFS, DFS, or Random).

Instructions (also shown in-game):

Use the "New Maze" button to create a new random maze.

Use "Replay Maze" to restart the current race.

Select solvers from the dropdowns and press "Race" to watch them compete.

