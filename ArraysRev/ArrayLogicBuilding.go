package arraysrev

func MoveZerosToEnd(nums []int) {
	insertPos := 0
	
	for _, val := range nums {
		if val != 0 {
			nums[insertPos] = val
			insertPos++
		}
	}
	
	for i:= insertPos; i < len(nums); i++ {
		nums[i] = 0
	}
}

func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	left := 0
	
	for right := 1; right < len(nums); right++ {
		if nums[left] != nums[right] {
			left++
			nums[left] = nums[right]
		}
	}
	
	return left + 1
}

// 1,1,1,2,2,3 k = 2 right = 2 left = 2
// right = left => same move left = 2, right = 3
// right != left => overwrite 1,1,2,2,2,3 left = 3, right = 4
// right = left => same move right = 5
// right != left => overwrite 1,1,2,2,3,3 left = 4, right = 6 break; 
func RemoveDuplicatesAtMostK(nums []int, k int) int {
	if len(nums) < k {
		return 0
	}
	
	left := k
	
	for right := k; right < len(nums); right++ {
		if nums[left - k] != nums[right] {
			nums[left] = nums[right]
			left++
		}
	}
	
	return left
}

func FindMissingNumber(nums []int) int {
	n := len(nums)
	
	totalSum := n * (n + 1)/2
	
	arraySum := 0
	for _, val := range nums {
		arraySum += val
	}
	
	missing := totalSum - arraySum
	
	return missing
}

func UnionOfTwoArrays(nums1 []int, nums2 []int) []int {
	result := []int{}
	
	left := 0
	right := 0
	
	for left < len(nums1) && right < len(nums2) {
		var val int
		if nums1[left] == nums2[right] {
			val = nums1[left]
			left++
			right++
		} else if nums1[left] < nums2[right] {
			val = nums1[left]
			left++
		}else if nums1[left] > nums2[right] {
			val = nums2[right]
			right++
		}
		
		if len(result) == 0 || result[len(result) - 1] != val {
			result = append(result, val)
		}
	}
	
	for left < len(nums1){
		if len(result) == 0 || result[len(result) - 1] != nums1[left] {
			result = append(result, nums1[left])
		}
		left++
	}
	
	for right < len(nums2) {
		if len(result) == 0 || result[len(result) - 1] != nums2[right] {
			result = append(result, nums2[right])
		}
		right++
	}
	
	return result
}

func IntersectionOfTwoArrays(nums1 []int, nums2 []int) []int {
	result := []int{}
	
	left, right := 0, 0
	
	for left < len(nums1) && right < len(nums2) {
		if nums1[left] == nums2[right] {
			result = append(result, nums1[left])
			left++
			right++
		} else if nums1[left] < nums2[right]{
			left++
		}else{
			right++
		}
	}
	
	return result
}