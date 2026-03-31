package arraysrev

import (
	"fmt"
	"slices"
)

func MajorityElement2(nums []int) []int {
	result := []int{}
	n := len(nums)
	
	freqMap := make(map[int]int)
	
	for _,val := range nums {
		freqMap[val]++
	}
	
	for key, value := range freqMap {
		if value > n/3 {
			result = append(result, key)
		}
	}
	
	return result
}

func MajorityElementOptimalVoting(nums []int) []int {
	result := []int{}
	n := len(nums)
	candidate1, count1 := 0, 0
	candidate2, count2 := 0, 0
	
	for _,val := range nums {
		if val == candidate1 {
			count1++
		}else if val == candidate2 {
			count2++
		} else if count1 == 0 {
			candidate1 = val
			count1 = 1
		}else if count2 == 0{
			candidate2 = val
			count2 = 1
		}else{
			count1--
			count2--
		}
	}
	
	count1, count2 = 0, 0
	for _,val := range nums {
		if val == candidate1 {
			count1++
		}else if val == candidate2{
			count2++
		}
	}
	
	if count1 > n/3 {
		result = append(result, candidate1)
	}
	
	if count2 > n/3 && candidate1 != candidate2{
		result = append(result, candidate2)
	}
	
	return result
}

func FindMissingRepeatingNumber(nums []int) []int {
	result := make([]int, 2)
	missing := -1
	repeating := -1
	set := make(map[int]bool)
	
	for _, val := range nums {
		if set[val] {
			repeating = val
			break
		}
		set[val] = true
	}
	
	n := len(nums)
	currentSum := 0
	for _,val := range nums {
		currentSum += val
	}
	currentSum = currentSum - repeating
	totalSum := n * (n + 1)/ 2;
	
	missing = totalSum - currentSum
	
	result[0] = repeating
	result[1] = missing
	
	return result
}

func FindMissingRepeatingNumberOptimal(nums []int) []int {
	n := len(nums)
	
	var sum, sumq int
	for _, v := range nums {
		sum += v
		sumq += v * v
	}
	
	expectedSum := n * (n + 1)/2
	expectedSq := n * (n + 1) * (2*n + 1)/6
	
	delta1 := expectedSum - sum // x - y
	delta2 := expectedSq - sumq // x^2 - y^2
	
	sumXY := delta2/delta1 // x + y
	
	missing := (delta1 + sumXY) / 2
	repeating := missing - delta1
	
	return []int{repeating, missing}
}

func NumberOfInversions(nums []int) int64 {	
	return MergeSort(nums, 0, len(nums) - 1)
}

func MergeSort(nums []int, start, end int) int64 {
	var count int64
	if start >= end {
		return count
	}
	
	mid := start + (end - start)/2

	count += MergeSort(nums, start, mid)
	count += MergeSort(nums, mid+1, end) 
	count += merge(nums, start, mid, end)
	
	return count
}

func merge(nums []int, start, mid, end int) int64 {
	temp := make([]int, (end - start) + 1)
	left, right, idx := start, mid + 1, 0
	var count int64
	
	for left <= mid && right <= end {
		if nums[left] <= nums[right] {
			temp[idx] = nums[left]
			idx++
			left++
		}else {
			temp[idx] = nums[right]
			count += (int64)(mid - left + 1)
			idx++
			right++
		}
	}
	
	for left <= mid {
		temp[idx] = nums[left]
		idx++
		left++
	} 
	
	for right <= end {
		temp[idx] = nums[right]
		right++
		idx++
	}
	
	copy(nums[start:end+1], temp)
	
	return count
}

func ReversePairs(nums []int) int {
	return MergeSortReversePairs(nums, 0, len(nums) - 1)
}

func MergeSortReversePairs(nums []int, start, end int) int {
	count := 0
	if start >= end {
		return count
	}
	
	mid := start + (end - start)/2
	count += MergeSortReversePairs(nums, start, mid)
	count += MergeSortReversePairs(nums, mid + 1, end)
	count += countReversePairs(nums, start, mid, end)
	mergePairs(nums, start, mid, end)
	
	return count
}

func mergePairs(nums []int, start, mid, end int) {
	temp := make([]int, (end - start) + 1)
	left, right, idx := start, mid + 1, 0
	
	for left <= mid && right <= end {
		if nums[left] <= nums[right] {
			temp[idx] = nums[left]
			idx++
			left++
		}else {
			temp[idx] = nums[right]
			idx++
			right++
		}
	}
	
	for left <= mid {
		temp[idx] = nums[left]
		idx++
		left++
	} 
	
	for right <= end {
		temp[idx] = nums[right]
		right++
		idx++
	}
	
	copy(nums[start:end+1], temp)
}

func countReversePairs(nums []int, start, mid, end int) int {
	right, count := mid + 1, 0
	
	for i:= start; i <= mid; i++ {
		for right <= end && nums[i] > 2 * nums[right] {
			right++
		}
		
		count += right - (mid + 1)
	}
	
	return count
}

func max(a,b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}

func MaxProduct(nums []int) int {
	maxSoFar := nums[0]
	minSoFar := nums[0]
	result := nums[0]
	
	for i := 1; i < len(nums); i++{
		if nums[i] < 0 {
			maxSoFar, minSoFar = minSoFar, maxSoFar
		}
		
		maxSoFar = max(nums[i], nums[i] * maxSoFar)
		minSoFar = min(nums[i], nums[i] * minSoFar)
		
		result = max(result, maxSoFar)
	}
	
	return result
}

func MergeTwoSortedArray(nums1, nums2 []int, m, n int) {
	left := m - 1
	right := 0
	
	for left >= 0 && right < n {
		if nums1[left] > nums2[right]{
			nums1[left], nums2[right] = nums2[right], nums1[left]
			left--
			right++
		}else {
			break
		}
	}
	
	slices.Sort(nums1[:m])
	slices.Sort(nums2)
	
	for i := m; i < m + n; i++ {
		nums1[i] = nums2[i - m]
	}
	
}

func MergeTwoSortedArrayBetter(nums1, nums2 []int, m, n int){
	left := m - 1
	right := n - 1
	idx := m + n - 1
	
	for right >= 0 {
		if left >= 0 && nums1[left] > nums2[right] {
			nums1[idx] = nums1[left]
			left--
		}else{
			nums1[idx] = nums2[right]
			right--
		}
		idx--
	}
	
	fmt.Println(nums1)
}