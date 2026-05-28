package heaps

import (
	"fmt"
)

func kthLargestElement(nums []int, k int) int {
	pq := NewPQ[int](func(a, b int) bool { return a < b})

	for _, val := range nums {
		pq.HPush(val)

		if pq.Len() > k {
			pq.HPoll()
		}
	}

	return pq.Peek()
}

func kthLargestElementQuickSelect(nums []int, k int) int {
	target := len(nums) - k;
	left , right := 0, len(nums) - 1

	for left <= right {
		pivotIndex := partition(nums, left, right)

		if pivotIndex == target {
			return nums[target]
		} else if pivotIndex < target {
			 left = pivotIndex + 1
		} else {
			right = pivotIndex - 1
		}
	}

	return -1
}

func partition(nums []int, left, right int) int {
	i := left
	pivot := nums[right]
	
	for j := left; j < right; j++ {
		if nums[j] <= pivot {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
	}

	nums[i], nums[right] = nums[right], nums[i]
	
	return i
}

type listNode struct {
	val int
	next *listNode
}

func mergeKLists(lists []*listNode) *listNode {
	pq := NewPQ[*listNode](func (a, b *listNode) bool { return a.val < b.val })

	for _, list := range lists {
		if list != nil {
			pq.HPush(list)
		}
	}

	dummy := &listNode{val: 0}
	curr := dummy

	for pq.Len() != 0 {
		node := pq.HPoll()
		curr.next = node
		curr = curr.next

		if node.next != nil {
			pq.HPush(node.next)
		}
	}

	return dummy.next
}

func leastInterval(tasks []byte, n int) int {
    freq := [26]int{}
    for i := range tasks {
        freq[tasks[i]-'A']++
    }

    pq := NewPQ[int](func(a, b int) bool { return a > b })
    for _, val := range freq {
        if val > 0 {
            pq.HPush(val)
        }
    }

    time := 0

    for pq.Len() != 0 {
        slots := n + 1
        var temp []int

        for slots > 0 && pq.Len() > 0 {
            count := pq.HPoll()
            if count-1 > 0 {
                temp = append(temp, count-1)
            }
            slots--    // decrement inside loop
            time++
        }

        for _, num := range temp {
            pq.HPush(num)
        }

        if pq.Len() != 0 {
            time += slots   // idle slots
        }
    }

    return time
}

func leastIntervalMath(tasks []byte, n int) int {
	freq := [26]int{}

	for i := range tasks {
		freq[tasks[i] - 'A']++
	}

	maxFreq := 0
	for _, val := range freq{
		maxFreq = max(maxFreq, val)
	}

	maxCount := 0;
	for _, val := range freq {
		if val == maxFreq {
			maxCount++
		}
	}

	formulaResult := (maxFreq - 1) * (n + 1) + maxCount

	return max(formulaResult, len(tasks))
}

func isNStraightHand(hand []int, groupSize int) bool {
	if len(hand) % groupSize != 0 { return false } 

	freq := make(map[int]int)

	for i := range hand {
		freq[hand[i]]++
	}
	
    pq := NewPQ[int](func (a, b int) bool { return a < b })

    for key, _ := range freq {
    	pq.HPush(key)
    }

    for pq.Len() != 0 {
    	start := pq.Peek()

     	for i := start; i < start + groupSize; i++ {
      		if _, ok := freq[i]; !ok {
        		return false
        	}

         	freq[i]--

          	if freq[i] == 0 {
           		if pq.Peek() != i {	return false }
             	pq.HPoll()
           	}
      	}
    }

    return true
}



func BasicsHeapMain(){
	fmt.Printf("Kth Largest element: %d\n", kthLargestElement([]int{3,2,1,5,6,4}, 2))
	fmt.Printf("Kth Largest element Using Quick Select: %d\n", kthLargestElementQuickSelect([]int{3,2,1,5,6,4}, 2))	
}