package binarysearch

func Search(nums []int, target int) int {
	if len(nums) == 0 {
		return -1
	}
	
	start := 0
	end := len(nums) - 1
	
	for start <= end {
		mid := start + (end - start)/2
		
		if nums[mid] == target {
			return mid
		} else if nums[mid] < target {
			start = mid + 1
		}else {
			end = mid - 1
		}
	}
	
	return -1
}

func LowerBound(nums []int, x int) int {
	ans := len(nums)
	if len(nums) == 0 {return 0}
	
	start := 0
	end := len(nums) - 1
	
	for start <= end {
		mid := start + (end - start)/2
		
		if nums[mid] >= x {
			ans = mid
			end = mid - 1
		}else{
			start = mid + 1
		}
	}
	
	return ans
}

func UpperBound (nums []int, target int) int {
	ans := len(nums)
	
	if len(nums) == 0 {return 0}
	
	start := 0
	end := len(nums) - 1

	for start <= end {
		mid := start + (end - start)/2
		
		if(nums[mid] > target){
			ans = mid
			end = mid - 1
		}else {
			start = mid + 1
		}
	}
	
	return ans
}

func GetFloorCeil(nums []int, x int) []int {
	floor := getFloor(nums, x)
	ceil := getCeil(nums, x)
	
	return []int{floor, ceil}
}

func getFloor(nums []int, x int) int {
	idx := UpperBound(nums, x)
	if idx == 0 {
		return -1
	}
	
	return nums[idx - 1]
}

func getCeil(nums []int, x int) int {
	idx := LowerBound(nums, x)
	if idx == len(nums) {
		return -1
	}
	
	return nums[idx]
}

func GetFirstLastOccurence(nums []int, target int) []int {
	if len(nums) == 0 {
		return []int{-1,-1}
	}
	
	first := LowerBound(nums, target)
	
	if first == len(nums) || nums[first] != target {
		return[]int{-1,-1}
	}
	
	last := UpperBound(nums, target) - 1
	
	return []int{first, last}
}

func SearchRotatedSortedArray1(nums []int, target int) int {
	if len(nums) == 0{
		return -1
	}
	
	start := 0
	end := len(nums) - 1
	
	for start <= end {
		mid := start + (end - start)/2
		
		if nums[mid] == target {
			return mid
		}
		
		if nums[start] <= nums[mid] {
			if nums[start] <= target && nums[mid] >= target {
				end = mid - 1
			}else{
				start = mid + 1
			}
		}else{
			if nums[mid] <= target && nums[end] >= target {
				start = mid + 1
			}else {
				end = mid - 1
			}
		}
	}
	
	return -1
}

func SearchRotatedSortedArray2(nums []int, target int) int {
	if len(nums) == 0{
		return -1
	}
	
	start := 0
	end := len(nums) - 1
	
	for start <= end {
		mid := start + (end - start)/2
		
		if nums[mid] == target {
			return mid
		}
		
		if (nums[start] == nums[mid] && nums[mid] == nums[end]) {
                start++;
                end--;
                continue;
            }
		
		if nums[start] <= nums[mid] {
			if nums[start] <= target && nums[mid] >= target {
				end = mid - 1
			}else{
				start = mid + 1
			}
		}else{
			if nums[mid] <= target && nums[end] >= target {
				start = mid + 1
			}else {
				end = mid - 1
			}
		}
	}
	
	return -1
}

func FindMin(arr []int) int {
    start := 0
    end := len(arr) - 1
    
    for start < end {
    	mid := start + (end - start) /2
   		
     	if arr[mid] > arr[end] {
    		start = mid + 1
      	}else{
       		end = mid
       	}
    }
    
    return arr[start]
}

func SingleNonDuplicate(nums []int) int {
   start := 0
   end := len(nums) - 1
   
   for start < end {
   		mid := start + (end - start)/ 2
     	
     	if mid % 2 == 1 {
      	mid--
      }
      
      if nums[mid] == nums[mid + 1] {
      	start = mid + 2
      }else {
      	end = mid
      }
   }
   
   return nums[start]
}

