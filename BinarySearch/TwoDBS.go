package binarysearch

import "math"

func RowWithMax1(matrix [][]int) int {
	n := len(matrix)
	m := len(matrix[0])
	
	countMax := 0
	
	index := -1
	
	for i := range n {
		countOnes := m - LowerBound(matrix[i], 1)
		
		if countMax < countOnes {
			countMax = countOnes
			index = i
		}
	}
	
	return index
}

func SearchMatrix(matrix [][]int, target int) bool {
	n := len(matrix)
	m := len(matrix[0])
	
	start := 0
	end := m * n - 1
	
	for start <= end {
		mid := start + (end - start) / 2
		
		row := mid / m
		col := mid % m
		
		if matrix[row][col] == target {
			return true
		}
			
		if matrix[row][col] < target {
			start = mid + 1
		} else {
			end = mid - 1
		}
	}
	
	return false
}

func SearchMatrix2(matrix [][]int, target int) bool {
	row := 0
	col := len(matrix[0]) - 1
	
	for row < len(matrix) && col >= 0 {
		element := matrix[row][col]
		
		if element == target {
			return true
		}
		
		if element > target {
			col--
		}else {
			row++
		}
	}
	
	return false
}

func maxIndex(arr [][]int, col int) int {
	n := len(arr)
	max := math.MinInt
	index := -1
	
	for i := range n {
		if arr[i][col] > max {
			max = arr[i][col]
			index = i
		}
	}
	
	return index
}

func PeakElement2D(mat [][]int) []int {
	m := len(mat[0])
	result := make([]int, 2)
	result[0] = -1
	result[1] = -1
	
	low := 0
	high := m - 1
	
	for low <= high {
		mid := low + (high - low) / 2
		
		row := maxIndex(mat, mid)
		
		left := math.MinInt
		if mid - 1 >= 0 {
			left = mat[row][mid - 1]
		}
		right := math.MinInt
		if mid + 1 < m {
			right = mat[row][mid + 1]
		}
		
		if mat[row][mid] > left && mat[row][mid] > right {
			result[0] = row
			result[1] = mid
			return result
		} else if mat[row][mid] < left {
			high = mid - 1
		}else{
			low = mid + 1
		}
	}
	
	return result
}

func countElementsSmallEqual(matrix [][]int, n, mid int) int {
	count := 0
	for i := range n {
		count += UpperBound(matrix[i], mid)
	}
	
	return count
}

func FindMedian2D(matrix [][]int) int {
	n := len(matrix)
	m := len(matrix[0])
	
	start := int(1e9) 
	end := int(-1e9)
	
	for i := range n {
		start = min(start, matrix[i][0])
		end = max(end, matrix[i][m - 1])
	}
	
	req := (m * n) / 2
	
	for start <= end {
		mid := start + (end - start) / 2
		count := countElementsSmallEqual(matrix, n , mid)
		
		if count <= req {
			start = mid + 1
		}else {
			end = mid - 1
		}
	}
	
	return start
}