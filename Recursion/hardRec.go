package recursion

import (
	"strings"
)

func LetterCombination(digits string) []string {
	var result []string
	
	if len(digits) == 0 {
		return result
	}
	
	mapping := []string{"", "", "abc", "def", "ghi", "jkl", "mno", "pqrs", "tuv", "wxyz"}
	
	var backtrack func(index int, current []byte)
	
	backtrack = func(index int, current [] byte) {
		if index == len(digits) {
			result = append(result, string(current))
			return
		}
		
		digit := digits[index] - '0'
		letters := mapping[digit]
		
		for i:= 0; i < len(letters); i++ {
			current = append(current, byte(letters[i]))
			backtrack(index + 1, current)
			current = current[:len(current) - 1]
		}
	}
	
	backtrack(0, []byte{})
	
	return result
}

func isPalindrome(str string, left,right int) bool {
	for left < right {
		if str[left] != str[right] {
			return false
		}
		left++
		right--
	}
	
	return true
}

func PalindromePartitioning(str string) [][]string {
	var result [][]string

	var backtrack func(int)
	var current []string
	
	backtrack = func(index int) {
		if index == len(str) {
			temp := make([]string, len(current))
			copy(temp, current)
			result = append(result, temp)
			return
		}
		
		for i := index; i < len(str); i++ {
			if isPalindrome(str, index, i) {
				current = append(current, str[index:i+1])
				backtrack(i + 1)
				current = current[:len(current) - 1]
			}
		}
	}
	
	backtrack(0)
	
	return result
}

func WordSearch(board [][]byte, word string) bool {
	var backtrack func(row, col, index int) bool
	
	backtrack = func(row, col, index int) bool {
		if index == len(word) {
			return true
		}
		
		if row < 0 || row >= len(board) || col < 0 || col >= len(board[0]) || board[row][col] != word[index] {
			return false
		}
		
		temp := board[row][col]
		board[row][col] = '#'
		
		found := backtrack(row + 1, col, index + 1) || backtrack(row - 1, col, index + 1) || backtrack(row, col + 1, index + 1) || backtrack(row, col - 1, index + 1)
		
		board[row][col] = temp
		
		return found
	}

	
	for i:= range len(board) {
		for j := 0; j < len(board[0]); j++ {
			if word[0] == board[i][j] {
				if backtrack(i, j, 0) {
					return true
				}
			}
		}
	}
	
	return false
}

func NqueensIntuitive(n int) [][]string {
	var result [][] string
	
	board := make([]string, n)
	for i := range n {
		board[i] = strings.Repeat(".", n)
	}
	
	var backtrack func(row int)
	var isSafe func(row, col int) bool
	
	isSafe = func(row, col int) bool {
		r := row
		c := col
		
		for r >= 0 && c >= 0 {
			if board[r][c] == 'Q' {
				return false
			}
			
			r--
			c--
		}
		
		r = row
		c = col
		
		for r >= 0 && c >= 0 {
			if board[r][c] == 'Q' {
				return false
			}
			r--
		}
		
		r = row
		c = col
		
		for r >= 0 && c < n {
			if board[r][c] == 'Q' {
				return false
			}
			r--
			c++
		}
		
		return true
	}
	
	backtrack = func (row int) {
		if row == n {
			temp := make([]string, len(board))
			copy(temp, board)
			result = append(result, temp)
			return
		}
		
		for col := range n {
			if isSafe(row, col) {
				temp := []byte(board[row])
				temp[col] = 'Q'
				board[row] = string(temp)
				
				backtrack(row + 1)
				
				temp = []byte(board[row])
				temp[col] = '.'
				board[row] = string(temp)
			}
		}
	}
	
	backtrack(0)
	
	return result
}

func NQueensOptimal(n int) [][]string {
	var result [][]string
	
	colUsed := make([]bool, n)
	leftDiagUsed := make([]bool, 2 * n - 1) // row - col
	rightDiagUsed := make([]bool, 2 * n - 1) // row + col
	
	board := make([][]byte, n)
	for i := range n{
		board[i] = make([]byte, n)
		for j := range n {
			board[i][j] = '.'
		}
	}
	
	var backtrack func(row int)
	var constructBoard func() []string
	
	constructBoard = func() []string {
		var current []string
		
		for i := range n {
			current = append(current, string(board[i]))
		}
		
		return current
	}
	
	backtrack = func(row int) {
		if row == n {
			temp := constructBoard()
			result = append(result, temp)
			return
		}
		
		for col := range n {
			ld := row - col + (n - 1)
			rd := row + col
			
			if !colUsed[col] && !leftDiagUsed[ld] && !rightDiagUsed[rd] {
				board[row][col] = 'Q'
				colUsed[col] = true
				leftDiagUsed[ld] = true
				rightDiagUsed[rd] = true
				
				backtrack(row + 1)
				
				board[row][col] = '.'
				colUsed[col] = false
				leftDiagUsed[ld] = false
				rightDiagUsed[rd] = false
			}
		}
	}

	backtrack(0)
	
	return result
}

func RatInMaze(grid [][]int) []string {
	var result []string
	if grid[0][0] == 0 || grid[len(grid) - 1][len(grid[0]) - 1] == 0 {
		return result
	}
	
	visited := make([][]bool, len(grid))
	for i := range visited {
		visited[i] = make([]bool, len(grid[0]))
	}
	
	visited[0][0] = true
	
	var current []byte
	
	var findPath func(row, col int)
	var isSafe func(row, col int) bool
	
	isSafe = func(row, col int) bool {
		if row >= 0 && row < len(grid) && col >= 0 && col < len(grid[0]) && !visited[row][col] && grid[row][col] == 1 {
			return true
		}
		
		return false
	}
	
	findPath = func(row, col int) {
		if row == len(grid) - 1 && col == len(grid[0]) - 1 {
			temp := make([]byte, len(current))
			copy(temp, current)
			result = append(result, string(temp))
			return
		}
		
		visited[row][col] = true
		
		if isSafe(row + 1, col) {
			current = append(current, 'D')
			findPath(row + 1, col)
			current = current[:len(current) - 1]
		}
		
		if isSafe(row - 1, col) {
			current = append(current, 'U')
			findPath(row - 1, col)
			current = current[:len(current) - 1]
		}
		
		if isSafe(row, col + 1) {
			current = append(current, 'R')
			findPath(row, col + 1)
			current = current[:len(current) - 1]
		}
		
		if isSafe(row, col - 1) {
			current = append(current, 'L')
			findPath(row, col - 1)
			current = current[:len(current) - 1]
		}
		
		visited[row][col] = false
	}
	
	findPath(0, 0)
	
	return result
}

func RatInMazeSimple(grid [][]int) []string {
	var result []string
	if grid[0][0] == 0 || grid[len(grid) - 1][len(grid[0]) - 1] == 0 {
		return result
	}
	
	visited := make([][]bool, len(grid))
	for i := range visited {
		visited[i] = make([]bool, len(grid[0]))
	}
	
	visited[0][0] = true
	
	var current []byte
	
	var findPath func(row, col int)
	var isSafe func(row, col int) bool
	
	isSafe = func(row, col int) bool {
		if row >= 0 && row < len(grid) && col >= 0 && col < len(grid[0]) && !visited[row][col] && grid[row][col] == 1 {
			return true
		}
		
		return false
	}

	findPath = func(row, col int) {		
		if row == len(grid) - 1 && col == len(grid[0]) - 1 {
			result = append(result, string(current))
            return		
		}
		
		visited[row][col] = true
		
		delRow := []int{-1, 0, 1, 0}
		delCol := []int{0, 1, 0, -1}
		dir := []byte{'U', 'R', 'D', 'L'}
		
		for i := range 4 {
			r1 := row + delRow[i]
			c1 := col + delCol[i]
			
			if isSafe(r1, c1){
				current = append(current, dir[i])
				findPath(r1, c1)
				current = current[:len(current) - 1]
			}
		}
		
		visited[row][col] = false
	}
	
	findPath(0, 0)
	
	return result
}

func SudokuSolver(board [][]byte) {
	var backtrack func(row, col int) bool
	var validSudoku func(row, col int, num byte) bool
	
	validSudoku = func(row, col int, num byte) bool {
		for c := range 9 {
			if board[row][c] == num {
				return false
			}
		}
		
		for r := range 9 {
			if board[r][col] == num {
				return false
			}
		}
		
		boxRow := (row/3)*3
		boxCol := (col/3)*3
		
		for i:= range 3 {
			for j:= range 3 {
				if board[boxRow + i][boxCol + j] == num {
					return false
				}
			}
		}
		
		return true
	}
	
	backtrack = func(row, col int) bool {
		n := 9
		
		if row == n {
			return true
		}
		
		if col == n {
			return backtrack(row + 1, 0)
		}
		
		if board[row][col] != '.' {
			return backtrack(row, col + 1)
		}
		
		for i := '1'; i <= '9'; i++ {
			if validSudoku(row, col, byte(i)) {
				board[row][col] = byte(i)
				
				if backtrack(row, col + 1) {
					return true
				}
				
				board[row][col] = '.'
			}
		}
		
		return false
	}
	
	backtrack(0, 0)
}

func SudokuSolverOptimal(board [][]byte) {
	var rowUsed [9][10]bool
	var colUsed [9][10]bool
	var boxUsed [9][10]bool
	
	for r := range 9 {
		for c := range 9 {
			if board[r][c] != '.' {
				num := board[r][c] - '0'
				rowUsed[r][num] = true
				colUsed[c][num] = true
				boxId := (r/3)*3 + (c/3)
				boxUsed[boxId][num] = true
			}
		}
	}
	
	var backtrack func(row, col int) bool
	backtrack = func(row, col int) bool {
		if row == 9 {
			return true
		}
		
		nextRow := row
		nextCol := col + 1
		if nextCol == 9 {
			nextRow++
			nextCol = 0
		}
		
		if board[row][col] != '.' {
			return backtrack(nextRow, nextCol)
		}
		
		for num := 1; num <= 9; num++ {
			boxId := (row/3)*3 + (col/3)
			
			if !rowUsed[row][num] && !colUsed[col][num] && !boxUsed[boxId][num] {
				board[row][col] = byte(num)
				rowUsed[row][num] = true
				colUsed[col][num] = true
				boxUsed[boxId][num] = true
				
				if(backtrack(nextRow,nextCol)) {
					return true
				}
				
				board[row][col] = '.'
				rowUsed[row][num] = false
				colUsed[col][num] = false
				boxUsed[boxId][num] = false
			}
		}
		
		return false
	}
	
	backtrack(0, 0)
}