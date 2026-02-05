package main

import "fmt"

func spiralOrder(matrix [][]int) []int {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
    	return []int{}
    }

	rows, cols := len(matrix), len(matrix[0])
	visited := make([][]bool, rows)
	var result []int

	for i := range visited {
		visited[i] = make([]bool, cols)
	}

	r, c := 0, 0
	// direction --> move right
	dir := 0
	// Direction with sequence {right, down, left, up}
	dirRow := []int{0, 1, 0, -1}
	dirCol := []int{1, 0, -1, 0}

	for k := 0; k < rows*cols; k++ {
		result = append(result, matrix[r][c])
		visited[r][c] = true

		// next move calculation
		nextRow, nextCol := r + dirRow[dir], c + dirCol[dir]
		if (nextCol >= cols || 
		nextCol < 0 || 
		nextRow >= rows || 
		nextRow < 0 || 
		visited[nextRow][nextCol]) {
			dir = (dir + 1) % 4
			nextRow, nextCol = r + dirRow[dir], c + dirCol[dir]
		}
		r, c = nextRow, nextCol
	}
	return result
}

func main() {
	mat := [][]int{
		{1, 2, 3, 4},
		{5, 6, 7, 8},
		{9, 10, 11, 12},
		{7, 8, 9, 10},
	}
	fmt.Println(spiralOrder(mat))
}