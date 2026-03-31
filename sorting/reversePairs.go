package sorting

func MergeSortForReversePairs(arr []int, start, end int) int {
	if start >= end {
		return 0
	}
	count := 0

	mid := (start + end) / 2

	count += MergeSortForReversePairs(arr, start, mid)
	count += MergeSortForReversePairs(arr, mid+1, end)
	count += countReversePairs(arr, start, mid, end)
	mergeForReversePairs(arr, start, mid, end)

	return count
}

func countReversePairs(arr []int, start, mid, end int) int {
	i := start
	count := 0

	for j := mid + 1; j <= end; j++ {
		for i <= mid && int64(arr[i]) <= 2*int64(arr[j]) {
			i++
		}
		count += (mid - i + 1)
	}
	return count
}

func mergeForReversePairs(arr []int, start, mid, end int) {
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
