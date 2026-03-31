package binarysearch

import (
	"math"
	"slices"
)

func FloorSqrt(n int64) int64 {
	var start int64
	start = 1
	end := n

	for start <= end {
		mid := start + (end - start)/ 2
		
		if mid * mid > n {
			end = mid - 1
		}else {
			start = mid + 1
		}
	}
	
	return end
}

func NthRoot(N int, M int) int {
	start := 1
	end := M
	
	for start <= end {
		mid := start + (end - start)/ 2
		value := power(mid, N, M)
		
		if value == M {
			return mid
		} else if value > M {
			end = mid - 1
		}else {
			start = mid + 1
		}
	}
	
	return -1
}

func power(base, exp, limit int) int {
	result := 1
	
	for range exp {
		if result > limit/base {
			return limit + 1
		}
		
		result *= base
	}
	
	return result
}

// [8,4,2,3] limit = 10
// start = 1 end = max(arr) = 8 mid = 4
// [2, 1, 1, 1] sum = 5 <= threshold yes, reduce it now.
// start = 1 end = 3 mid = 2
// [4 + 2 + 1 + 2] = 9 <= threshold. yes reduce it now. 
// start = 1 end = 1 mid = 1
// [8, 4, 2, 3] sum = 17 >= threshold, no increase number.
// start = 1 end = 0  break; result = 2. 
func FindSmallestDivisor(nums []int, limit int) int {
	start := 1
	end := slices.Max(nums)

	for start <= end {
		mid := start + (end - start)/2
		value := smallestDivisorHelper(nums, mid, limit)
		
		if value {
			end = mid - 1
		}else{
			start = mid + 1
		}
	}
	return start
}

func smallestDivisorHelper(nums []int, div, target int) bool {
	result := 0
	
	for _, num := range nums {
		val := (num + div - 1)/div
		result += val
	}
	
	if result > target {
		return false
	}
	
	return true
}

// nums = [7, 15, 6, 3], h = 8
// start = 1 end = 15 mid = 8 => 8 bananas per hour.
// [1 + 2 + 1 + 1] = 5 <= 8 yes reduce it.
// start = 1 end = 8 mid = 4 => 4 bananas per hour.
// [2 + 4 + 2 + 1] = 9 > 8 no increase it.
// start = 5 end = 8 mid = 6 => 6 bananas per hour.
// [2 + 3 + 1 + 1] = 7 <= 8 yes reduce it. 
// start = 5 end = 5 mid = 5 => 5 bananas per hour.
// [2 + 3 + 2 + 1] = 8 <= 8 yes reduce it. 
// start = 5 end = 4 break. ans = 5
func KokoEatingBananas(nums []int, h int) int {
	start := 1
	end := slices.Max(nums)
	
	for start <= end {
		mid := start + (end - start)/2
		
		values := eatingPerHour(nums, mid)
		
		if values <= h {
			end = mid - 1
		}else{
			start = mid + 1
		}
	}
	
	return start
}

func eatingPerHour(nums []int, hour int) int {
	total := 0
	
	for _, num := range nums {
		total += (num + hour - 1)/hour
	}
	
	return total
}

// nums = [7, 7, 7, 7, 13, 11, 12, 7], m = 2, k = 3
// start = min(nums) = 7 end = max(nums) = 13 mid = 10
// [y,y,y] = 1 bouquet || [y, n, n, n, y] => total = 1 bouquet, less than m no. increase it.
// start = 11 end = 13 mid = 12 
// [y,y,y] = 1 bouquet || [y,n] XX || [y,y,y] = 1 => total = 2, equal to m yes. reduce it. 
// start = 11 end = 11 mid = 11
// [y,y,y] = 1 bouquet || [y,n] xx || [y,n] || [y,y] => total 1 less tham n no, increase it. 
// start = 12 end = 11 break;
func MBouquets(nums []int, m, k int) int {
	start := slices.Min(nums)
	end := slices.Max(nums)
	
	if m * k > len(nums){
		return -1
	}
	
	for start <= end {
		mid := start + (end - start)/2
		values := canMakeBouquets(nums, m, k, mid)
		
		if values {
			end = mid - 1
		}else{
			start = mid + 1
		}
	}
	
	return start
}

func canMakeBouquets(nums []int, m, k, day int) bool {
	bouquets := 0
	consecutive := 0
	
	for _, num := range nums {
		if num <= day {
			consecutive++
			if consecutive == k {
				bouquets++
				consecutive = 0
			}
			
			if bouquets >= m {
				return true
			}
		}else{
			consecutive = 0
		}
	}
	
	return bouquets >= m
}

//  n = 6, k = 4, nums = [0, 3, 4, 7, 10, 9]
// start := 0 end = max(nums) - min(nums) = 10 mid = 5
// placement = [0, 7] => only 2 cows less than limit reduce distance.
// start = 0 end = 4 mid = 2
// placement = [0, 3, 7, 9] = 4 yes possible ans = 2 increase distance.
// start = 3 end = 4 mid = 3 
// placement = [0, 3, 7, 10] = 4 yes possible ans = 3 increase distance.
// start = 4 end = 4 mid = 4 
// placement = [0, 7] no not possible reduce distance 
// start = 4 end = 3 break. ans = 3
func canPlaceCows(nums []int, k, distance int) bool {
	placed := 1
	lastPlaced := 0
	
	for i := 1; i < len(nums); i++ {
		if nums[i] - nums[lastPlaced] >= distance {
			placed++
			lastPlaced = i
			
			if placed >= k {
				return true
			}
		}
	}
	
	return placed >= k
}

func AggressiveCows(nums []int, k int) int {
	start := 0
	slices.Sort(nums)
	end := nums[len(nums) - 1] - nums[0]
	
	if k > len(nums) {
		return -1
	}
	
	for start <= end {
		mid := start + (end - start) / 2
		values := canPlaceCows(nums, k, mid)
		
		if values {
			start = mid + 1
		}else {
			end = mid - 1
		}
	}
	
	return end
}

func Sum[T int | int32| int64 | float32 | float64](s []T) T {
	var sum T
	for _, v :=  range s {
		sum += v
	}
	
	return sum
}

func allocateBooks(nums []int, m, pages int) bool {
	students := 1
	currSum := nums[0]
	
	for i := 1; i < len(nums); i++ {
		if currSum + nums[i] > pages {
			students++
			currSum = nums[i]
			
			if students > m {
				return false
			}
		}else {
			currSum += nums[i]
		}
	}
	
	return students <= m
}

func BookAllocationProblem(nums []int, m int) int {
	start := slices.Max(nums)
	end := Sum(nums)
	
	for start <= end {
		mid := start + (end - start)/2
		values := allocateBooks(nums, m, mid)
		
		if values {
			end = mid - 1
		} else {
			start = mid + 1
		}
	}
	
	return start
}

// arr = [1, 2, 3, 4, 5, 6, 7, 8, 5, 1]
// start = 0 end = 9 mid = 4 element = 5
func PeakElement(arr []int) int {
	start := 0
	end := len(arr) - 1
	
	for start < end {
		mid := start + (end - start) /2 
		
		if arr[mid] < arr[mid + 1] {
			start = mid + 1
		}else{
			end = mid
		}
	}
	
	return start
}

// arr1 = [2, 4, 6], arr2 = [1, 3, 5]
// n1 = 3, n2 = 3 n = 6 leftElement = n + 1 / 2 = 7/2 = 3 so 3 elements on the left and 3 on the right.
// start := 0 end = n1 = 3 (make smaller array as n1) || mid1 = 1 mid2 = left - mid1 = 3 - 1 = 2
// so 1 element from arr1 and 2 from arr2 it will look like this. 
// 2   | 4, 6
// 1,3 | 5     => l1 = arr1[mid1 - 1] = 2 | l2 = arr[mid2 - 1] = 3 | r1 = arr[mid1] | r2 = arr[mid2]
// l1 <= r2 && l2 <= r1 if even max(l1, l2) + min(r1,r2) / 2 = (3 + 4)/2 = 7/2 = 3.5 ans
// =================================================================================
//  arr 2 = [2, 4, 6], arr1 = [1, 3]    <- |
// n1 = 3, n2 = 2 here n1 > n2   change positions, n1 = 2, n2 = 3, n = 5 left = (n + 1)/2 = 6/2 = 3
// start := 0 end = 2 || mid1 = 1 mid2 = 3 - 1 = 2 so 1 element from arr1 and 2 from arr2
// 2   | 4,6
// 1,3 | +inf => l1 = arr[mid1 - 1] = 2 | l2 = arr[mid2 - 1] = 3 | r1 = arr[mid1] = 4 | r2 = +inf
// l1 <= r2 yes && l2 <= r1 yes if max(l1, l2) = 3 ans
func MedianTwoSortedArrays(arr1 []int, arr2 []int) float64 {
	n1 := len(arr1)
	n2 := len(arr2)
	
	if n1 > n2 {
		return MedianTwoSortedArrays(arr2, arr1)
	}
	n := n1 + n2
	left := (n + 1)/2
	
	start := 0
	end := n1
	
	for start <= end {
		mid1 := start + (end - start) / 2
		mid2 := left - mid1
		
		l1 := math.MinInt
		l2 := math.MinInt
		r1 := math.MaxInt
		r2 := math.MaxInt
		
		if mid1 - 1 >= 0 {
			l1 = arr1[mid1 - 1]
		}
		if mid2 - 1 >= 0 {
			l2 = arr2[mid2 - 1]
		}
		if mid1 < n1 {
			r1 = arr1[mid1]
		}
		if mid2 < n2 {
			r2 = arr2[mid2]
		}
		
		if l1 <= r2 && l2 <= r1 {
			if n % 2 == 0 {
				return (math.Max(float64(l1), float64(l2)) + math.Min(float64(r1), float64(r2)))/2.0
			}else {
				return math.Max(float64(l1), float64(l2))
			}
		} else if l1 > r2 {
			end = mid1 - 1
		}else {
			start = mid1 + 1
		}
	}
	
	return -1
}

// a = [2, 3, 6, 7, 9], b = [1, 4, 8, 10], k = 5
// here lets take k elements on the left since we want kth element and kth element will be max(l1, l2) so here 5 elements on the left and rest on the right. 
// n1 = 4 and n2 = 5 and n = 9 || left = k = 5 
// mid2 = k - mid1 we must ensure 0 <= mid2 <= n2 so mid2 can be written as:
// 0 <= k - mid1 <= n2 => 0 <= k - mid1  => mid1 <= k
// also k - mid1 <= n2 => mid1 >= k - n2 ||
// final condition = k - n2 <= mid1 <= k but mid1 should also be 0 <= mid1 <= n1 so 
// max(0, k - n2) <= mid1 <= min(k, n1)
func KthElement(a []int, b []int, k int) int {
	n1, n2 := len(a), len(b)	
	if n1 > n2 {
		return KthElement(b, a, k)
	}
	
	if k > n1 + n2 || k <= 0 {
		return -1
	}
	
	left := k
	start := max(0, k - n2)
	end := min(k, n1)
	
	for start <= end {
		mid1 :=  start + (end - start) / 2
		mid2 := left - mid1
		
		l1 := math.MinInt
		l2 := math.MinInt
		r1 := math.MaxInt
		r2 := math.MaxInt
		
		if mid1 > 0 {
			l1 = a[mid1 - 1]
		}
		if mid2 > 0 {
			l2 = b[mid2 - 1]
		}
		if mid1 < n1 {
			r1 = a[mid1]
		}
		if mid2 < n2 {
			r2 = b[mid2]
		}
		
		if l1 <= r2 && l2 <= r1 {
		 	return max(l1, l2)
		} else if l1 > r2 {
			end = mid1 - 1
		}else {
			start = mid1 + 1
		}
	}
	
	return -1
}

// arr= [3, 6, 12, 19, 33, 44, 67, 72, 89, 95], k = 2
// curr_diff = [3, 6, 7, 14, 11, 23, 5, 17, 6] max = 23 put one in between 23 diff. 
// curr_diff = [3, 6, 7, 14, 11, 11, 12, 5, 17, 6] max = 17 put in between 17 diff.
// curr_diff = [3, 6, 7, 14, 11, 11, 12, 5, 8, 9, 6]
func GasStation(nums []int, k int) float64 {
	n := len(nums)
	
	low, high := 0.0, 0.0
	for i := 1; i < n; i++ {
		high = math.Max(high, float64(nums[i] - nums[i - 1]))
	}
	
	for high-low > 1e-6 {
		mid  := low + (high - low)/2
		
		if canPlaceStations(nums, k, mid) {
			high = mid
		}else {
			low = mid
		}
	}
	
	return high
}

func canPlaceStations(nums []int, station int, distance float64) bool {
	newStations := 0
	n := len(nums)
	
	for i:= 1; i < n; i++ {
		gap := float64(nums[i] - nums[i - 1])
		
		needed := (gap)/distance
		
		newStations += int(needed)
		if newStations > station {
			return false
		}
	}
	
	return newStations <= station
}

func splitArray(nums []int, k, sum int) bool {
	currSum := 0
	count := 1
	
	for _, num := range nums {
		if currSum + num > sum {
			currSum = num
			count++
			
			if count > k {
				return false
			}
		}else {
			currSum += num
		}
	}
	
	return count <= k
}

func LargestSumSubArray(nums []int, k int) int {
	start := slices.Max(nums)
	end := Sum(nums)
	
	for start <= end {
		mid := start + (end - start) / 2
		
		if splitArray(nums, k, mid) {
			end = mid - 1
		} else {
			start = mid + 1
		}
	}
	
	return start
}