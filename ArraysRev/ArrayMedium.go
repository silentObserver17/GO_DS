package arraysrev

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

func MajorityElement(nums []int) int {
	freqMap := make(map[int]int)
	
	for _, val := range nums {
		freqMap[val]++
		if(freqMap[val] > len(nums)/2) {return val}
	}
	
	return -1
}

func MajorityElementOptimal(nums []int) int {
	count := 0
	candidate := -1
	
	for _,val := range nums {
		if count == 0 {
			candidate = val
			count++
		}else if val == candidate {
			count++
		}else if val != candidate {
			count--
		}
	}
	
	count = 0
	for _,val := range nums {
		if val == candidate {
			count++
		}
	}
	
	if count > len(nums)/2 {return candidate}
	return -1
}

// [1, 2, 5, 3, 1, 2] maxSoFar = 2
// num = 2 [2] maxSoFar = 2
// num = 1 [2] maxSoFar = 2
// num = 3 [2,3] maxSoFar = 3
// num = 5 [2,3,5] maxSoFar = 5
// num = 2 no change
// num = 1 no change
func Leaders(nums []int) []int {
	if len(nums) == 0 {
		return []int{}
	}
	
	n := len(nums)
	maxSoFar := -1
	result := []int{}
	
	for i := n-1; i >= 0; i-- {
		if nums[i] > maxSoFar{
			result = append(result, nums[i])
			maxSoFar = nums[i]
		}
	}
	
	slices.Reverse(result)
	return result
}

func rearrangeArray(nums []int) []int {
	positive := 0
	negative := 1
	result := make([]int, len(nums))
	
	for _, val := range nums {
		if val >= 0 {
			result[positive] = val
			positive += 2
		}else{
			result[negative] = val
			negative += 2
		}
	}
	
	return result
}

func PrintMatrixSpiral(matrix [][]int) []int {
	result := []int{}
	
	top, bottom := 0, len(matrix) - 1
	left, right := 0, len(matrix[0]) - 1
	
	for top <= bottom && left <= right {
		for col := left; col <= right ; col++ {
			result = append(result, matrix[top][col])
		}
		top++
		
		for row := top; row <= bottom; row++ {
			result = append(result, matrix[row][right])
		}
		right--
		
		if(top <= bottom) {
			for col := right; col >= left; col-- {
				result = append(result, matrix[bottom][col])
			}
			bottom--
		}
		
		if(left <= right){
			for row := bottom; row >= top; row-- {
				result = append(result, matrix[row][left])
			}
			left++
		}
	}
	
	return result
}

// [1,2,3] => [1,4,7] =>  [7,4,1]
// [4,5,6] => [2,5,8] =>  [8,5,2]
// [7,8,9] => [3,6,9] =>  [9,6,3]
func RotateMatrix(matrix [][]int){
	transposeMatrix(matrix)
	reverseArray(matrix)
	fmt.Println(matrix)
}

func transposeMatrix(matrix [][]int) {
	n := len(matrix)
	
	for i:= 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}
}

func reverseArray(matrix [][]int) {
	n := len(matrix)
	
	for i := range n {
		left, right := 0, n - 1
		for left < right {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
			left++
			right--
		}
	}
}

// nums = [1, 3, 5, -7, 6, -3], target = 0
// x + y = target => y = target - x
// 0 - 1 = -1 [1 -> 0]
// 0 - 3 = -3 [1 -> 0, 3 -> 1]
// 0 - 5 = -5 [1 -> 0, 3 -> 1, 5 -> 2]
// 0 - (-7) = 7 [1 -> 0, 3 -> 1, 5 -> 2, -7 -> 3]
// 0 - 6 = -6 [1 -> 0, 3 -> 1, 5 -> 2, -7 -> 3, 6 -> 4]
// 0 - (-3) = 3 yes return [1, 5] 
func TwoSum(nums []int, target int) []int {
	prefixMap := make(map[int]int)
	
	for idx, val := range nums {
		prefix := target - val
		
		if index,ok := prefixMap[prefix]; ok {
			return []int{index, idx}
		}
		
		prefixMap[val] = idx
	}
	
	return []int{-1,-1}
}

// a + b + c = 0 => a = -(b + c)
func ThreeSum(nums []int) [][]int {
	result := [][]int{}
	slices.Sort(nums)
	
	for i := 0; i < len(nums) - 2; i++ {
		if i > 0 && nums[i] == nums[i - 1] {continue}
		
		left, right := i + 1, len(nums) - 1
		for left < right {
			sum := nums[i] + nums[left] + nums[right]
			if sum == 0 {
				result = append(result, []int{nums[i], nums[left], nums[right]})
				left++
				right--
				
				for left < right && nums[left] == nums[left - 1] {left++}
				for left < right && nums[right] == nums[right + 1] {right--}
			} else if sum < 0 {
				left++
			}else{
				right--
			}
		}
	}
	
	return result
}

func FourSum(nums []int, target int) [][]int {
	result := [][]int{}
	slices.Sort(nums)
	
	for i := 0; i < len(nums) - 3; i++ {
		if i > 0 && nums[i] == nums[i - 1] {continue}
		for j := i + 1; j < len(nums) - 2; j++ {
			if j > i + 1 && nums[j] == nums[j - 1] {continue}
			left, right := j + 1, len(nums) - 1
			
			for(left < right){
				sum := nums[i] + nums[j] + nums[left] + nums[right]				
				if sum == target {
					result = append(result, []int{nums[i], nums[j], nums[left], nums[right]})
					left++
					right--
					
					for left < right && nums[left] == nums[left - 1] {left++}
					for left < right && nums[right] == nums[right + 1] {right--}
				}else if sum > target {
					right--
				}else{
					left++
				}
			}
		}
	}
	
	return result
}

func SortZeroOneTwo(nums []int) {
	countZero := 0
	countOnes := 0
	countTwo := 0
	
	for _, num := range nums {
	    if num == 0 {
	        countZero++
	    } else if num == 1 {
	        countOnes++
	    } else if num == 2 {
	        countTwo++
	    }
	}
	
	index := 0
	for countZero != 0 {
		nums[index] = 0
		countZero--
		index++
	}
	
	for countOnes != 0 {
		nums[index] = 1
		countOnes--
		index++
	}
	
	for countTwo != 0 {
		nums[index] = 2
		countTwo--
		index++
	}
}

func SortZeroOneTwoDutch(nums []int){
	low, mid := 0, 0
	high := len(nums) - 1
	
	for mid <= high {
		if nums[mid] == 0 {
			nums[low],nums[mid] = nums[mid], nums[low]
			low++
			mid++
		}else if nums[mid] == 1 {
			mid++
		}else if nums[mid] == 2 {
			nums[high],nums[mid] = nums[mid], nums[high]
			high--
		}
	}
}

func KadaneAlgorithm(nums []int) int {
	maxSum := math.MinInt32
	sum := 0
	
	for _, num := range nums {
		sum += num
		if sum > maxSum {
			maxSum = sum
		}
		
		if sum < 0 {
			sum = 0
		}
	}
	
	return maxSum
}

func generatePermutationsNormal(nums []int) [][]int {
	result := [][]int{}
	used := make([]bool, len(nums))
	
	generatePermutationsBacktrack(nums, []int{}, used, &result)
	return result
}

func generatePermutationsBacktrack(nums []int, current []int, used []bool, result *[][]int) {
	if len(current) == len(nums) {
		*result = append(*result, current)
		return
	}
	
	for i := 0; i < len(nums); i++ {
		if used[i] || (i > 0 && nums[i] == nums[i - 1] && !used[i - 1]){continue}
	 	
		current = append(current, nums[i])
		used[i] = true
		
		generatePermutationsBacktrack(nums, current, used, result)
		
		current = current[:len(current) - 1]
		used[i] = false
	}
}

func generatePermutationsSwapping(nums []int) [][]int {
	result := [][]int{}
	
	generatePermutationsSwappingBacktracking(nums, &result, 0)

	return result
}

func generatePermutationsSwappingBacktracking(nums []int, result *[][]int, start int){
	if start == len(nums) {
		temp := make([]int, len(nums))
		copy(temp, nums)
		*result = append(*result, temp)
		return
	}
	
	for i := start; i < len(nums); i++ {
		nums[i], nums[start] = nums[start], nums[i]
		generatePermutationsSwappingBacktracking(nums, result, start + 1)
		nums[i], nums[start] = nums[start], nums[i]
	}
}

func compareSlices(a,b []int) bool {
	if len(a) != len(b) {return false}
	
	for i:= range a {
		if a[i] != b[i]{
			return false
		}
	}
	return true
}

func NextPermutation(nums []int) {
	permutations := generatePermutationsSwapping(nums)
	slices.SortFunc(permutations, func(a, b []int) int {
		for i := 0; i < len(a) && i < len(b); i++ {
			if c := cmp.Compare(a[i], b[i]); c != 0 {
				return c
			}
		}
		return cmp.Compare(len(a), len(b))
	})
	
	for i:=0; i < len(permutations); i++ {
		if compareSlices(permutations[i], nums){
			if i + 1 < len(permutations){
				copy(nums, permutations[i + 1])
				break
			}
			copy(nums, permutations[0])
		}
	}
	
	fmt.Println(nums)
}

func reverse(nums []int, left, right int) {
	for left < right {
		nums[left], nums[right] = nums[right], nums[left]
		left++
		right--
	}
}

func NextPermutationOptimal(nums []int) {
	pivot := -1
	n := len(nums)
	
	for i := n-2; i >= 0; i-- {
		if nums[i] < nums[i + 1] {
			pivot = i
			break
		}
	}
	
	if pivot == -1 {
		reverse(nums, 0, n-1)
		return
	}
	
	for i := n - 1; i > pivot; i-- {
		if nums[i] > nums[pivot] {
			nums[i], nums[pivot] = nums[pivot], nums[i]
			break
		}
	}
	
	reverse(nums, pivot+1, n - 1)
	fmt.Println(nums)
}