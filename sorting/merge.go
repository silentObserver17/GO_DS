package sorting

func MergeSort(arr []int, start, end int) {
	if start >= end {
		return
	}

	mid := (start + end) / 2

	MergeSort(arr, start, mid)
	MergeSort(arr, mid+1, end)
	merge(arr, start, mid, end)
}

func merge(arr []int, start, mid, end int) {
	temp := make([]int, end-start+1)
	left := start
	right := mid + 1
	idx := 0

	for left <= mid && right <= end {
		if arr[left] <= arr[right] {
			temp[idx] = arr[left]
			left++
		} else {
			temp[idx] = arr[right]
			right++
		}
		idx++
	}

	for left <= mid {
		temp[idx] = arr[left]
		idx++
		left++
	}

	for right <= end {
		temp[idx] = arr[right]
		idx++
		right++
	}

	copy(arr[start:end+1], temp)
}
