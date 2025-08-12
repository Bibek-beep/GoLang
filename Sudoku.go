package main

import "fmt"

var field = [9][9]int{
	{9, 8, 5, 4, 0, 1, 0, 0, 0},
	{0, 0, 0, 0, 3, 0, 0, 0, 0},
	{1, 0, 6, 0, 0, 0, 0, 0, 0},
	{0, 0, 0, 5, 0, 0, 0, 0, 0},
	{4, 0, 2, 0, 0, 9, 0, 0, 3},
	{0, 9, 0, 0, 6, 3, 4, 0, 0},
	{0, 6, 0, 0, 1, 0, 0, 0, 0},
	{0, 0, 0, 3, 0, 6, 0, 0, 5},
	{2, 0, 0, 0, 8, 0, 0, 0, 1},
}

func draw() {
	for _, row := range field {
		fmt.Println(row)
	}
	fmt.Println()
}

func canput(x int, y int, value int) bool {
	return !alreadyinVertical(x, y, value) &&
		!alreadyinHorizaontal(x, y, value) &&
		!alreadyinSquare(x, y, value)
}

func alreadyinVertical(x int, y int, value int) bool {
	for i := range [9]int{} {
		if field[i][x] == value {
			return true
		}
	}
	return false
}

func alreadyinHorizaontal(x int, y int, value int) bool {
	for i := range [9]int{} {
		if field[y][i] == value {
			return true
		}
	}
	return false
}

func alreadyinSquare(x int, y int, value int) bool {
	sx, sy := int(x/3)*3, int(y/3)*3
	for dy := range [3]int{} {
		for dx := range [3]int{} {
			if field[sy+dy][sx+dx] == value {
				return true
			}
		}
	}
	return false
}

func next(x int, y int) (int, int) {
	nextX, nextY := (x+1)%9, y
	if nextX == 0 {
		nextY = y + 1
	}
	return nextX, nextY
}

func solve(x int, y int) bool {
	if y == 9 {
		return true
	}
	if field[y][x] != 0 {
		return solve(next(x, y))
	} else {
		for i := range [9]int{} {
			var v = i + 1
			if canput(x, y, v) {
				field[y][x] = v
				if solve(next(x, y)) {
					return true
				}
				field[y][x] = 0
			}
		}
		return false
	}
}

func main() {
	draw()
	if solve(0, 0) {
		fmt.Println("Found Solution")
		draw()
	} else {
		fmt.Println("No Solution")
	}
}
