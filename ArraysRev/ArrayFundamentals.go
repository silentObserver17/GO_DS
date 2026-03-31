package arraysrev

import (
	"math"
)

func LinearSearch(nums []int, target int) int {
	for idx,val := range nums {
		if val == target{
			return idx
		}
	}
	
	return -1;
}

func LargestNumber(nums[]int) int {
	if len(nums) == 0 {
		panic("empty slice")
	}
	
	maxNum := math.MinInt64
	
	for _, val := range nums {
		if val > maxNum {
			maxNum = val
		}
	}
	
	return maxNum
}

func SecondLargestElement(nums []int) int {
	if len(nums) < 2 {return -1}
	
	largest := nums[0]
	secondLargest := math.MinInt64
	foundSecond := false
	
	for _, val := range nums {
		if val > largest {
			secondLargest = largest
			largest = val
			foundSecond = true
		} else if val > secondLargest && val != largest {
			secondLargest = val
			foundSecond = true
		}
	}
	
	if !foundSecond {
		return -1
	}
	
	return secondLargest
}

func MaximumConsecutiveOnes(nums []int) int {
	counter := 0
	maxCounter := 0
	
	for _, val := range nums {
		if val == 1 {
			counter++
		}else{
			if maxCounter < counter {
				maxCounter = counter
			}
			counter = 0
		}
	}
	
	if counter > maxCounter {
		return counter
	}
	
	return maxCounter
}

func RotateLeftArrayByOne(nums []int) {
	storeFirst := nums[0]
	
	for i:= 1; i < len(nums); i++ {
		nums[i - 1] = nums[i]
	}
	
	nums[len(nums) - 1] = storeFirst
}

func RotateLeftArrayByOneGo(nums [] int){
	storeFirst := nums[0]
	
	copy(nums, nums[1:])
	nums[len(nums) - 1] = storeFirst
}

func RotateLeftByK(nums []int, k int) {
	n := len(nums)
	if n == 0 {return}
	k = k % n
	
	storeK := make([]int, k)
	
	copy(storeK, nums[:k])
		
	for i:= k; i < n; i++ {
		nums[i - k] = nums[i]
	}
	
	copy(nums[n - k:], storeK)
}

