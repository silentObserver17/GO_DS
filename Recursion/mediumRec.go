package recursion

import (
	"fmt"
	"slices"
	"strings"
)

func CombinationSum(candidates []int, target int) [][]int {
	var path []int
	var result [][]int
	
	var backtrack func(remain int, start int, depth int)
	
	backtrack = func(remain int, start int, depth int) {
		indent := strings.Repeat("    ", depth)
		
		// base case
		if remain == 0 {
			fmt.Printf("%s✅ Found: %v\n", indent, path)
			temp := make([]int, len(path))
			copy(temp, path)
			result = append(result, temp)
			return
		}
		
		if remain < 0 {
			fmt.Printf("%s❌ Dead End: %v (Sum > Target)\n", indent, path)
			return
		}
		
		for i := start; i < len(candidates); i++ {
			path = append(path, candidates[i])
			fmt.Printf("%s-> Pick %d | Path: %v | Remaining: %d\n", indent, candidates[i], path, remain-candidates[i])
			
			backtrack(remain - candidates[i], i, depth + 1)
			
			path = path[:len(path)-1]
			fmt.Printf("%s<- Backtrack | Restored Path: %v\n", indent, path)
		}
	}
	
	backtrack(target, 0, 0)
	return result
}

func CombinationSum2(nums []int, target int) [][]int {
	slices.Sort(nums)
	var result [][]int
	var current []int
	
	var backtrack func(index, remain int)
	
	backtrack = func(index, remain int) {
		if remain == 0 {
			temp := make([]int, len(current))
			copy(temp, current)
			result = append(result, temp)
		}
		
		if remain < 0 {
			return
		}
		
		for i := index; i < len(nums); i++ {
			if i > index && nums[i] == nums[i - 1] {
				continue
			}
			
			if nums[i] > target {
				break
			}
			
			current = append(current, nums[i])
			backtrack(i + 1, remain - nums[i])
			current = current[:len(current) - 1]
		}
	}
	
	backtrack(0, target)
	
	return result
}

func SubsetSum1(nums []int) []int {
	var result []int
	slices.Sort(nums)
	
	var backtrack func(sum int, index int)
	
	backtrack = func(sum int, index int) {
		result = append(result, sum)
		
		for i := index; i < len(nums); i++ {
			sum += nums[i]
			backtrack(sum, i + 1)
			sum -= nums[i]
		}
	}
	
	backtrack(0, 0)
	
	return result
}

func Subsets2(nums []int) [][]int {
	var result [][]int
	var current []int
	
	slices.Sort(nums)
	
	var backtrack func(index int) 
	
	backtrack = func(index int) {
		temp := make([]int, len(current))
		copy(temp, current)
		result = append(result, temp)
		
		for i := index; i < len(nums); i++ {
			if i > index && nums[i] == nums[i - 1]{
				continue
			}
			
			current = append(current, nums[i])
			backtrack(i + 1)
			current = current[:len(current) - 1]
		}
	}
	
	backtrack(0)
	
	return result
}

func CombinationSum3(k int, n int) [][]int {
	var result [][]int
	var current []int 
	
	var backtrack func(index int, remain int)
	
	backtrack = func(index int, remain int) {
		if len(current) == k {
			if remain == 0 {
				temp := make([]int, len(current))
				copy(temp, current)
				result = append(result, temp)
			}
			return
		}
		
		if remain < 0 || index > 9{
			return
		}
		
		for i := index; i <= 9; i++ {
			if i > remain {
				break
			}
			current = append(current, i)
			backtrack(i + 1, remain - i)
			current = current[:len(current) - 1]
		}
	}
	
	backtrack(1, n)
	
	return result
}

func PermutationUsingUsed(nums []int) [][]int {
	var result [][]int
	used := make([]bool, len(nums))
	
	var backtrack func(current []int)
	
	backtrack = func(current []int) {
		if len(current) == len(nums) {
			temp := make([]int, len(current))
			copy(temp, current)
			result = append(result, temp)
			return
		}
		
		for i := range nums {
			if !used[i] {
				used[i] = true
				current = append(current, nums[i])
				
				backtrack(current)
				
				used[i] = false
				current = current[:len(current) - 1]
			}
		}
	}
	
	backtrack([]int{})
	
	return result
}

func PermutationUsingUsedWithoutDuplicates(nums []int) [][]int {
	var result [][]int
	slices.Sort(nums)
	used := make([]bool, len(nums))
	
	var backtrack func(current []int)
	
	backtrack = func(current []int) {
		if len(current) == len(nums) {
			temp := make([]int, len(current))
			copy(temp, current)
			result = append(result, temp)
			return
		}
		
		for i := range nums {
			if !used[i] {
				if i > 0 && nums[i] == nums[i - 1] && !used[i - 1]{
					continue
				}
				used[i] = true
				current = append(current, nums[i])
				backtrack(current)
				
				used[i] = false
				current = current[:len(current) - 1]
			}
		}
	}
	
	backtrack([]int{})
	
	return result
}

func PermutationsUsingSwap(nums []int) [][]int {
	var result [][]int
	
	var backtrack func(index int)
	
	backtrack = func(index int) {
		if index == len(nums) {
			temp := make([]int, len(nums))
			copy(temp, nums)
			result = append(result, temp)
			return
		}
		
		for i := index; i < len(nums); i++ {
			nums[i], nums[index] = nums[index] , nums[i]
			backtrack(index + 1)
			nums[i], nums[index] = nums[index], nums[i]
		}
	}
	
	backtrack(0)
	return result
}