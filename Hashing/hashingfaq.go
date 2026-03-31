package hashing

import (
	"math"
	"slices"
)

func LongestConsecutiveSequenceBrute(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	
	currLen := 1
	maxLen := 1
	
	slices.Sort(nums)
	
	for i := 1; i < n; i++ {
		if nums[i] == nums[i - 1]{
			continue
		} else if nums[i] == nums[i - 1] + 1 {
			currLen++
		}else {
			if maxLen < currLen {
				maxLen = currLen
			}
			currLen = 1
		}
	}
	
	if currLen > maxLen{
		return currLen
	}
	
	return maxLen
}

func LongestConsecutiveSequenceBetter(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	slices.Sort(nums)
	
	lastSmaller := math.MaxInt
	maxLen := 1
	currLen := 0
	
	for _, num := range nums {
		if num - 1 == lastSmaller {
			lastSmaller = num
			currLen++
		} else if num != lastSmaller {
			lastSmaller = num
			currLen = 1
		}
		
		if maxLen < currLen {
			maxLen = currLen
		}
	}
	
	return maxLen
}

func LongestConsecutiveSequenceOptimal(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}

	set := make(map[int]struct{})
	
	for _,num := range nums {
		set[num] = struct{}{}
	}
	
	maxLen := 0
	
	for num := range set {
		if _, exists := set[num - 1]; !exists {
			current := num
			length := 1
			
			for {
				if _, exists := set[current + 1]; exists {
					current++
					length++
				}else {
					break
				}
			}
			
			if length > maxLen {
				maxLen = length
			}
		}
	}
	
	return maxLen
}

// 10, 5, 2, 7, 1, 9 and k = 15
// sum = 0, maxLen = 0
// sum = 0 + 10 = 10, rem = 10 - 15 = -5 => map = [10 -> 0]
// sum = 10 + 5 = 15, sum == k maxLen = 2, map [10 -> 0, 15 -> 1]
// sum = 15 + 2 = 17, rem = 17 - 15 = 2 map [10 -> 0, 15 -> 1, 17 -> 2]
// sum = 17 + 7 = 24, rem = 24 - 15 = 9 map [10 -> 0, 15 -> 1, 17 -> 2, 24 -> 3]
// sum = 24 + 1 = 25, rem = 25 - 15 = 10 map has 10, curr len = 4 - 0 = 4 maxLen = 4 
// map = [10 -> 0, 15 -> 1, 17 -> 2, 24 -> 3, 25 -> 4]
// sum = 25 + 9 = 34 rem = 34 - 15 = 19 map [10 -> 0, 15 -> 1, 17 -> 2, 24 -> 3, 25 -> 4, 34 -> 5]

func LongestSubarrySumK(nums []int, k int) int {
	n := len(nums)
	if n == 0{
		return 0
	}
	
	sumMap := make(map[int]int)
	sum := 0
	maxLen := 0
	sumMap[0] = -1
	
	for i, num := range nums {
		sum += num
		
		if idx , exists := sumMap[sum - k]; exists {
			len := i - idx
			if len > maxLen {
				maxLen = len
			}
		}
		
		if _, exists := sumMap[sum]; !exists {
			sumMap[sum] = i
		}
	}
	
	return maxLen
}

func CountSubarraySum(nums []int, k int) int {
	n := len(nums)
	if n == 0{
		return 0
	}
	
	sumMap := make(map[int]int)
	count := 0
	sum := 0
	sumMap[0] = 1
	
	for _, num := range nums {
		sum += num
		
		if freq, exists := sumMap[sum - k]; exists {
			count += freq
		}
		
		sumMap[sum]++
	}
	
	return count
}

func sortString(s string) string {
	runes := []rune(s)
	slices.Sort(runes)
	return string(runes)
}

func GroupAnagramsBruteForce(strs []string) [][]string {
	if strs == nil && len(strs) == 0 {
		return [][]string{}
	}
	
	result := [][]string{}
	visited := make([]bool, len(strs))
	
	for i := 0; i < len(strs); i++ {
		if visited[i] {
			continue
		}
		
		group := []string{strs[i]}
		visited[i] = true
		
		sortedI := sortString(strs[i])
		
		for j:= i + 1; j < len(strs); j++ {
			if visited[j] {
				continue
			}
			
			if sortedI == sortString(strs[j]){
				group = append(group, strs[j])
				visited[j] = true
			}
		}
		result = append(result, group)
	}
	
	return result
}

func GroupAnagrams(strs []string) [][]string {
	if strs == nil && len(strs) == 0 {
		return [][]string{}
	}

	hashmap := make(map[string][]string)
	result := [][]string{}
	
	for _, str := range strs {
		sortedString := sortString(str)
		
		if _, exists := hashmap[sortedString]; !exists {
			hashmap[sortedString] = []string{}
		}
		
		hashmap[sortedString] = append(hashmap[sortedString], str)
	}
	
	for _, value := range hashmap {
		result = append(result, value)
	}
	
	return result
}