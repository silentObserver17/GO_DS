package graphs

import (
	"fmt"
)

func DepthFirstSearch(V int, adj [][]int) {
	vis := make([]bool, V)

	var dfsTraversal func (int)
	
	dfsTraversal = func(node int) {
		vis[node] = true
		fmt.Println(node)
		
		for _, val := range adj[node] {
			if !vis[val] {
				dfsTraversal(val)
			}
		}
	}
	
	for i := 0; i < V; i++ {
		if !vis[i] {
			dfsTraversal(i)
		}
	}
 }

func BreadthFirstSearch(V int, adj [][]int) {
	vis := make([]bool, V)

	var bfs func(int)

	bfs = func(node int) {
		var que []int
		que = append(que, node)

		vis[node] = true

		for len(que) != 0 {
			start := que[0]
			que = que[1:]

			fmt.Println(start)

			for _, neighbor := range adj[start] {
				if !vis[neighbor] {
					que = append(que, neighbor)
					vis[neighbor] = true
				}
			}
		}
	}

	for i := 0; i < V; i++ {
		if !vis[i] {
			bfs(i)
		}
	}
}


func NumberOfProvices(isConnected [][]int) int {
	n := len(isConnected)

	adj := make([][]int, n)
	
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if isConnected[i][j] == 1 && i != j {
				adj[i] = append(adj[i], j)
			}
		}
	}

	vis := make([]bool, n + 1)
	
	var bfs func(int)

	bfs = func(node int) {
		var que []int

		que = append(que, node)
		vis[node] = true

		for len(que) != 0 {
			element := que[0]
			que = que[1:]

			for _, it := range adj[element] {
				if !vis[it] {
					vis[it] = true
					que = append(que, it)
				}
			}
		}
	}

	result := 0
	
	for i := range n {
		if !vis[i] {
			result++
			bfs(i)			
		}
	}

	return result
}

type Pair struct {
	Row, Col, Time int
}

func RottingOrange(grid [][]int) int {
	n := len(grid)
	m := len(grid[0])

	if grid == nil || n == 0 {	return 0 }

	vis := make([][]bool, n)

	for i := 0; i < n; i++ {
		vis[i] = make([]bool, m)
	}

	que := []Pair{}

	fresh := 0

	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			if grid[i][j] == 2 && !vis[i][j] {
				que = append(que, Pair{i, j, 0})
			} else if grid[i][j] == 1 {
				fresh++
			}
		}
	}

	totalTime := 0
	rowIndex := []int{-1, 0, 1, 0}
	colIndex := []int{0, 1, 0 ,-1}
	count := 0

	for len(que) != 0 {
		node := que[0]
		que = que[1:]

		row := node.Row
		col := node.Col
		time := node.Time

		totalTime = max(totalTime, time)

		for i := 0; i < 4; i++ {
			nrow := row + rowIndex[i]
			ncol := col + colIndex[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && grid[nrow][ncol] == 1 && !vis[nrow][ncol] {
				que = append(que, Pair{nrow, ncol, time + 1})
				vis[nrow][ncol] = true
				count++
			}
		}
	}

	if fresh != count {	return -1 }

	return totalTime
}

func floodFill(image [][]int, sr int, sc int, color int) [][]int {
	n := len(image)
	m := len(image[0])

	ans := make([][]int, n)
	for i := range ans {
		ans[i] = make([]int, m)
		copy(ans[i], image[i])
	}

	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, m)
	}
	
	var dfs func(int, int)
	rowIndex := []int{-1, 0, 1, 0}
	colIndex := []int{0, 1, 0, -1}
	initColor := image[sr][sc]

	if initColor == color {
		return image
	}
	
	dfs = func (row , col int) {
		vis[row][col] = true
		ans[row][col] = color

		for i := 0; i < 4; i++ {
			nrow := row + rowIndex[i]
			ncol := col + colIndex[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && !vis[nrow][ncol] && image[nrow][ncol] == initColor {
				dfs(nrow, ncol)
			}
		}
	}

	dfs(sr, sc)

	return ans
}

func updateMatrix(mat [][]int) [][]int {
	n := len(mat)
	m := len(mat[0])

	ans := make([][]int, n)
	for i := range ans {
		ans[i] = make([]int, m)
	}

	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, m)
	}

	var que [][]int

	for i := range n {
		for j := range m {
			if mat[i][j] == 0 {
				vis[i][j] = true
				ans[i][j] = 0
				que = append(que, []int{i, j, 0})
			}
		}
	}

	delRow := []int{-1, 0, 1, 0}
	delCol := []int{0, 1, 0, -1}

	for len(que) != 0 {
		cell := que[0]
		row := cell[0]
		col := cell[1]
		dist := cell[2]

		que = que[1:]

		for i := 0; i < 4; i++ {
			nrow := row + delRow[i]
			ncol := col + delCol[i]

			if nrow >=0 && nrow < n && ncol >= 0 && ncol < m && !vis[nrow][ncol] {
				que = append(que, []int{nrow, ncol, dist + 1})
				vis[nrow][ncol] = true
				ans[nrow][ncol] = dist + 1
			}
		}
	}
	
	return ans	
}

func surroundRegions(board [][]byte) {
	n := len(board)
	m := len(board[0])

	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, m)
	}

	delRow := []int{-1, 0, 1, 0}
	delCol := []int{0, 1, 0, -1}

	var dfs func(int, int)

	dfs = func(row, col int) {
		vis[row][col] = true

		for i := range 4 {
			nrow := row + delRow[i]
			ncol := col + delCol[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && !vis[nrow][ncol] && board[nrow][ncol] == 'O' {
				dfs(nrow, ncol)
			}
		}
	}
	
	for j := range m {
		if board[0][j] == 'O' && !vis[0][j] {
			dfs(0, j)
		}

		if board[n - 1][j] == 'O' && !vis[n - 1][j] {
			dfs(n-1, j)
		}
	}

	for i := range n {
		if board[i][0] == 'O' && !vis[i][0] {
			dfs(i, 0)
		} 

		if board[i][m - 1] == 'O' && !vis[i][m - 1] {
			dfs(i, m - 1)
		}
	}

	for i := range n {
		for j := range m {
			if !vis[i][j] && board[i][j] == 'O' {
				board[i][j] = 'X'
			}
		}
	}
}

func numEnclaves(grid [][]int) int {
	n := len(grid)
	m := len(grid[0])

	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, m)
	}

	delRow := []int{-1, 0, 1, 0}
	delCol := []int{0, 1, 0, -1}

	var dfs func(int, int)

	dfs = func(row, col int) {
		vis[row][col] = true

		for i := range 4 {
			nrow := row + delRow[i]
			ncol := col + delCol[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && !vis[nrow][ncol] && grid[nrow][ncol] == 1 {
				dfs(nrow, ncol)
			}
		}
	}

	for j := range m {
		if grid[0][j] == 1 && !vis[0][j] {
			dfs(0, j)
		}

		if grid[n - 1][j] == 1 && !vis[n - 1][j] {
			dfs(n-1, j)
		}
	}

	for i := range n {
		if grid[i][0] == 1 && !vis[i][0] {
			dfs(i, 0)
		} 

		if grid[i][m - 1] == 1 && !vis[i][m - 1] {
			dfs(i, m - 1)
		}
	}

	ans := 0
	
	for i := range n{
		for j := range m {
			if !vis[i][j] && grid[i][j] == 1 {
				ans++
			}
		}
	} 

	return ans
}

func CycleDetectionUndirected(V int, adj [][]int) bool {
	vis := make([]bool, V)

	var dfs func(node int, parent int) bool

	dfs = func(node int, parent int) bool {
		vis[node] = true

		for _, neighbour := range adj[node] {
			if !vis[neighbour] {
				if dfs(neighbour, node) {
					return true
				}
			} else if neighbour != parent {
				return true
			}
		}

		return false
	}

	var bfs func(node int) bool 

	bfs = func(start int) bool {
		var que [][]int

		que = append(que, []int{start, -1})
		vis[start] = true

		for len(que) != 0 {
			curr := que[0]
			que = que[1:]

			node := curr[0]
			parent := curr[1]

			for _, val := range adj[node] {
				if !vis[val] {
					que = append(que, []int{val, node})
					vis[val] = true
				}else if val != parent {
					return true
				}
			}
		}

		return false
	}

	for i := 0; i < V; i++ {
		if !vis[i] {
			if dfs(i, -1) {
				return true
			}

			if bfs(i) {
				return true
			}
		}
	}

	return false
}

func numIslands(grid [][]byte) int {
	n := len(grid)
	m := len(grid[0])

	vis := make([][]bool, n)
	for i := range vis {
		vis[i] = make([]bool, m)
	}

	rowIndex := []int{-1, 0, 1, 0}
	colIndex := []int{0, 1, 0, -1}

	// var bfs func(int, int)

	// bfs = func(row int, col int) {
	// 	var que [][]int

	// 	que = append(que, []int{row, col})
	// 	vis[row][col] = true

	// 	for len(que) != 0 {
	// 		cell := que[0]
	// 		que = que[1:]

	// 		r := cell[0]
	// 		c := cell[1]

	// 		for i := 0; i < 4; i++ {
	// 			nrow := r + rowIndex[i]
	// 			ncol := c + colIndex[i]

	// 			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && grid[nrow][ncol] == '1' && !vis[nrow][ncol] {
	// 				que = append(que, []int{nrow, ncol})
	// 				vis[nrow][ncol] = true
	// 			}
	// 		}
	// 	}
	// }

	var dfs func(int, int)

	dfs = func(row, col int) {
		vis[row][col] = true

		for i := range 4 {
			nrow := row + rowIndex[i]
			ncol := col + colIndex[i]

			if nrow >= 0 && nrow < n && ncol >= 0 && ncol < m && grid[nrow][ncol] == '1' && !vis[nrow][ncol] {
				dfs(nrow, ncol)
			}
		}
	}

	count := 0
	for i := range n {
		for j := range m {
			if !vis[i][j] && grid[i][j] == '1' {
				count++
				dfs(i, j)
			}
		}
	}

	return count
}

func isBipartite(graph [][]int) bool {
    n := len(graph)

    color := make([]int, n)

    for i := range color {
    	color[i] = -1
    }

    var dfs func(node, color int) bool 

    dfs = func(node, col int) bool {
    	color[node] = col

     	for _, val := range graph[node] {
      		if color[val] == -1 {
        		if !dfs(val, 1 - col) {
          			return false
          		}
        	}else if color[val] == col {
         		return false
         	}
      	}
    	
    	return true
    }

    for i := 0; i < n; i++ {
    	if color[i] == -1 {
     		if !dfs(i, 0) {
       			return false
       		}
     	}
    }

    return true
}