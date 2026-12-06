package main

import (
	"bufio"
	"fmt"
	"os"
)

func Parse(filename string) [][]rune{
	file, _ := os.Open(filename)
	fscanner := bufio.NewScanner(file)

	grid := [][]rune{}
	for fscanner.Scan() {
		row := []rune{}
		for _, c := range fscanner.Text() {
			row = append(row, c)
		}
		grid = append(grid, row)
	}

	return grid
}

func Part1(filename string, debug bool) int {
	grid := Parse(filename)

	if debug {
		for _, row := range grid {
			fmt.Println(row)
		}

		fmt.Println("Grid Size: ", len(grid), "x", len(grid[0]))
	}

	squares := 0
	// check each point in the grid for a square
	// except the final row and column since they cannot be the top left corner of a square
	for x := 0; x < len(grid)-1; x++ {
		for y := 0; y < len(grid[x])-1; y++ {

			squaresFound := 0
			point := grid[x][y]

			// d x d
			//
			// y, x --------- y, x+d
			// |               |
			// |               |
			// |               |
			// |               |
			// |               |
			// y+d, x ------- y+d, x+d

			// find start tree [x, y]
			if point == '#' {

				// find tress to the right [xr, y]
				for xr := x + 1; xr < len(grid[x]); xr++ {

					// for each tree to the right check for a square [xr, y]
					if grid[xr][y] == '#' {
						d := xr - x

						// check if bottom right tree exists [xr, y+d] and
						// check if bottom left tree exists [x, y+d]
						if y+d < len(grid[x]) &&
							grid[x+d][y+d] == '#' &&
							grid[x][y+d] == '#' {
							squaresFound += 1
						}
					}
				}
			}

			if debug && squaresFound > 0 {
				fmt.Println(squaresFound, " squares found at: ", x, y)
			}

			squares += squaresFound
		}
	}

	return squares
}

func Part2(filename string, debug bool) int {
	grid := Parse(filename)

	if debug {
		for _, row := range grid {
			for _, c := range row {
				fmt.Printf("%c",c)
			}
			fmt.Println()
		}

		fmt.Println("Grid Size: ", len(grid), "x", len(grid[0]))
	}

	squares := 0
	// check each point in the grid for a square
	// except the final row and column since they cannot be the top left corner of a square
	for x := 0; x < len(grid)-1; x++ {
		for y := 0; y < len(grid[x])-1; y++ {

			squaresFound := 0
			point := grid[x][y]

			// find centre of the square
			// center of the square is the midpoint of the two points

			// then check if the other two points exist in the grid

			//         , - ~ ~ ~ - ,
			//     , 1               ' 3
			//   ,     \                 ,
			//  ,        \        /       ,
			// ,           \               ,
			// ,             c             ,
			// ,               \           ,
			//  ,     /          \        ,
			//   ,                 \     ,
			//    4                  , 2
			//       ' - , _ _ _ ,  '

			// a = cx - x1
			// b = cy - y1

            // x1 = cx - a
			// y1 = cy - b
			// x2 = cx + b
			// y2 = cy - a
			// x3 = cx + a
			// y3 = cy + b
			// x4 = cx - b
			// y4 = cy + a
		
			// find start tree [x, y]
			if point == '#' {

				// check against all other tress
				for x2 := 0; x2 < len(grid); x2++ {
					for y2 := 0; y2 < len(grid[x2]); y2++ {

						// skip if the tree is the same as the starting tree
						if x2 == x && y2 == y {
							continue
						}

						if grid[x2][y2] != '#' {
							continue
						}

						if x2 < x {
							continue
						}

						// // find centre of the square
						cx := float64(x + x2) / float64(2)
						cy := float64(y + y2) / float64(2)

						if cx == 0 || cy == 0 {
							continue
						}

						a := float64(cx - float64(x))
						b := float64(cy - float64(y))

						x3 := int(cx - b)
						y3 := int(cy + a)

						x4 := int(cx + b)
						y4 := int(cy - a)

						if x3 >= 0 && x3 < len(grid) && y3 >= 0 && y3 < len(grid[x3]) &&
							x4 >= 0 && x4 < len(grid) && y4 >= 0 && y4 < len(grid[x4]) &&
							grid[x3][y3] == '#' && grid[x4][y4] == '#' &&
							x2-x3 == x4 -x && y2 - y3 == y4 - y {

							squaresFound += 1

							if debug {
								fmt.Println()
								fmt.Println("centre",cx, cy)
								
								for i,r := range grid{
									for j,c := range r {

										if i == x && j == y {
											fmt.Print("1")
										} else if i == x2 && j == y2 {
											fmt.Print("2")
										} else if i == x3 && j == y3 {
											fmt.Print("3")
										} else if i == x4 && j == y4 {
											fmt.Print("4")
										} else if i == int(cx) && j == int(cy) {
											fmt.Print("c")
										} else {
											fmt.Printf("%c",c)
										}
									}
									fmt.Println()
								}
								fmt.Println()
							}	
						}	
					}
				}
			
				grid[x][y] = 'x'
			
				if debug{
					for _, row := range grid {
						for _, c := range row {
							fmt.Printf("%c", c)
						}
						fmt.Println()
					}
				}

				if debug && squaresFound > 0 {
					fmt.Println(squaresFound, " squares found at: ", x, y)
				}
				
				squares += squaresFound
			}
		}
	}

	return squares
}

func main() {
	fmt.Println("Advent-Of-Code 2026 - Day03")
	fmt.Printf("Tests : Answer to Part 1 = %v\n", Part1("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 1 = %v\n", Part1("inputs.txt", false))
	fmt.Printf("Tests : Answer to Part 2 = %v\n", Part2("tests.txt", false))
	fmt.Printf("Inputs: Answer to Part 2 = %v\n", Part2("inputs.txt", false))
}
