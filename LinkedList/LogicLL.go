package linkedlist

import "fmt"

func AddTwoNumbers(linkedList1 *ListNode, linkedList2 *ListNode) *ListNode {
	dummy := &ListNode{Data: 0}
	current := dummy
	carry := 0

	for linkedList1 != nil || linkedList2 != nil || carry != 0 {
		x := 0
		if linkedList1 != nil {
			x = linkedList1.Data
		}
		y := 0
		if linkedList2 != nil {
			y = linkedList2.Data
		}

		sum := x + y + carry
		carry = sum / 10
		value := sum % 10

		newNode := &ListNode{Data: value}
		current.Next = newNode
		current = current.Next

		if linkedList1 != nil {
			linkedList1 = linkedList1.Next
		}

		if linkedList2 != nil {
			linkedList2 = linkedList2.Next
		}
	}

	return dummy.Next
}

func SeggregateOddEven(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	oddTail := head
	evenTail := head.Next
	evenHead := head.Next

	for evenTail != nil && evenTail.Next != nil {
		oddTail.Next = evenTail.Next
		oddTail = oddTail.Next

		evenTail.Next = oddTail.Next
		evenTail = evenTail.Next
	}
	oddTail.Next = evenHead

	return head
}

func SortLinkedList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}

	var zeroHead *ListNode
	var zeroTail *ListNode
	var oneHead *ListNode
	var oneTail *ListNode
	var twoHead *ListNode
	var twoTail *ListNode

	current := head

	for current != nil {
		next := current.Next
		current.Next = nil

		switch current.Data {
		case 0:
			if zeroHead == nil {
				zeroHead = current
				zeroTail = current
			} else {
				zeroTail.Next = current
				zeroTail = current
			}
		case 1:
			if oneHead == nil {
				oneHead = current
				oneTail = current
			} else {
				oneTail.Next = current
				oneTail = current
			}
		case 2:
			if twoHead == nil {
				twoHead = current
				twoTail = current
			} else {
				twoTail.Next = current
				twoTail = current
			}
		}

		current = next
	}

	if zeroHead != nil {
		if oneHead != nil {
			zeroTail.Next = oneHead
		} else {
			zeroTail.Next = twoHead
		}
	}

	if oneTail != nil {
		oneTail.Next = twoHead
	}

	if zeroHead != nil {
		return zeroHead
	} else if oneHead != nil {
		return oneHead
	}

	return twoHead
}

// 0 -> 1 -> 2 -> 3 -> 4 -> 5
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Data: 0}
	dummy.Next = head
	
	fast := dummy
	slow := dummy
	
	for i := 1; i <= n; i++ {
		fast = fast.Next
	}
	
	for fast.Next != nil {
		fast = fast.Next
		slow = slow.Next
	}
	
	slow.Next = slow.Next.Next
	
	return dummy.Next
}

func ReverseLinkedList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	
	var prev *ListNode
	curr := head
	var next *ListNode
	
	for curr != nil {
		next = curr.Next
		
		curr.Next = prev
		prev = curr
		curr = next
	}
	
	return prev
}

func ReverseLLRecursion(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	
	reversedHead := ReverseLLRecursion(head.Next)
	
	head.Next.Next = head
	head.Next = nil
	
	return reversedHead
}

func AddOneBrute(head *ListNode) *ListNode {
	if head == nil {
		return head
	}
	
	head = ReverseLinkedList(head)
	
	current := head
	carry := 1
	
	for current != nil && carry > 0 {
		sum := current.Data + carry
		
		current.Data = sum % 10
		carry = sum/10
		
		if current.Next == nil && carry > 0 {
			newNode := &ListNode{Data: carry}
			current.Next = newNode
			carry = 0
		}
		
		current = current.Next
	}
	
	return ReverseLinkedList(head)
}

func AddOneOptimal(head *ListNode) *ListNode {
	carry := helperAddOne(head)
	
	if carry > 0 {
		newHead := &ListNode{Data: carry}
		newHead.Next = head
		return newHead
	}
	
	return head
}

func helperAddOne(head *ListNode) int {
	if head == nil {
		return 1
	}
	
	carry := helperAddOne(head.Next)
	
	sum := head.Data + carry
	head.Data = sum % 10
	carry = sum / 10
	
	return carry
}

func MiddleOfLL(head *ListNode) *ListNode {
	if head == nil {
		return head
	}
	
	fast := head
	slow := head
	
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
	}
	
	return slow
}

func DeleteMiddleLL(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	
	fast := head
	slow := head
	var prev *ListNode
	
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		prev = slow
		slow = slow.Next
	}
	
	prev.Next = slow.Next
	
	return head
}

// 1 -> 2 -> 3 -> 2 -> 1
// 1 -> 2 -> 3 <- 2 <- 1
func PalindromeLL(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}
	
	middle := MiddleOfLL(head)
	reverse := ReverseLinkedList(middle)
	
	left := head
	right := reverse
	
	for right != nil {
		if right.Data != left.Data {
			return false
		}
		
		right = right.Next
		left = left.Next
	}
	
	return true
}

func IntersectionPointYLLHeadStart(headA, headB *ListNode) *ListNode {
	if headA == nil || headB == nil {
		return nil
	}
	
	lenA := 0
	lenB := 0
	
	currA := headA
	currB := headB
	
	for currA != nil {
		lenA++
		currA = currA.Next
	}
	
	for currB != nil {
		lenB++
		currB = currB.Next
	}
	
	if lenA > lenB {
		return getInsersectionPoint(headA, headB, lenA - lenB)
	}
	
	return getInsersectionPoint(headB, headA, lenB - lenA)
}

func getInsersectionPoint(headA, headB *ListNode, diff int) *ListNode {
	for i:= 0; i < diff; i++ {
		headA = headA.Next
	}
	
	for headA != headB {
		headA = headA.Next
		headB = headB.Next
	}
	
	return headA
}

func getIntersectionPointOptimal(headA, headB *ListNode) *ListNode {
	if headA == nil || headB == nil {
		return nil
	}
	
	p1 := headA
	p2 := headB
	
	for p1 != p2 {
		if p1 == nil {
        p1 = headB
	    } else {
	        p1 = p1.Next
	    }
	
	    if p2 == nil {
	        p2 = headA
	    } else {
	        p2 = p2.Next
	    }
	}
	
	return p1
}

func LoopInLL(head *ListNode) bool {
	slow := head
	fast := head
	
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		
		if fast == slow {
			return true
		}
	}
	
	return false
}

// L -> length from head to cycle start 
// C -> cycle length
// x -> distance travelled by pointer from starting point to meeting point. 
// slow = L + x
// fast = L + x + kC
// fast = 2 * slow
// L + x + kC = 2(L + x)
// kC = L + x => kC = x + (kC - x)
// L = kC - x
func StartingPointLoop(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return nil
	}
	
	fast := head
	slow := head
	
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
		
		if fast == slow {
			ptr1 := head
			ptr2 := slow
			
			for ptr1 != ptr2 {
				ptr1 = ptr1.Next
				ptr2 = ptr2.Next
			}
			
			return ptr1
		}
	}
	
	return nil
}

func LengthOfLoop(head *ListNode) int {
	if head == nil || head.Next == nil {
		return 0
	}
	
	fast := head
	slow := head
	
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next
		
		if fast == slow {
			count := 1
			fast = fast.Next
			
			for fast != slow {
				fast = fast.Next
				count++
			}
			return count
		}
	}
	
	return 0
}

 
func LogicLinkedListMain() {
	sumTwoLLArr1 := []int{5, 4}
	sumTwoLLArr2 := []int{4}
	linkedList1 := ArrayToLinkedList(sumTwoLLArr1)
	linkedList2 := ArrayToLinkedList(sumTwoLLArr2)

	sumTwoLL := AddTwoNumbers(linkedList1, linkedList2)
	fmt.Printf("Adding Two Linked List: %v\n", LLTraversal(sumTwoLL))

	seggrateArray := []int{1, 2, 3, 4, 5}
	seggregateLL := ArrayToLinkedList(seggrateArray)
	seggregateLL = SeggregateOddEven(seggregateLL)
	fmt.Printf("Seggregate Odd Even Linked List: %v\n", LLTraversal(seggregateLL))
	
	sort012Arr := []int{1, 0, 2, 0, 1}
	sortLL := ArrayToLinkedList(sort012Arr)
	sortLL = SortLinkedList(sortLL)
	fmt.Printf("Sort Zero One Two LL: %v\n", LLTraversal(sortLL))
	
	removeNthFromEndArr := []int{1,2,3,4,5}
	removeNth:= ArrayToLinkedList(removeNthFromEndArr)
	removeNth = RemoveNthFromEnd(removeNth, 2)
	fmt.Printf("Remove Nth from the LL: %v\n", LLTraversal(removeNth))
	
	reverseArr := []int{1,2,3,4,5}
	reverseLL := ArrayToLinkedList(reverseArr)
	// reverseLL = ReverseLinkedList(reverseLL)
	reverseLL = ReverseLLRecursion(reverseLL)
	// fmt.Printf("Reversing Linked List: %v\n", LLTraversal(reverseLL))
	fmt.Printf("Reversing LL Using Recursion: %v\n", LLTraversal(reverseLL))
	
	addOne := []int{9,9}
	addOneLL := ArrayToLinkedList(addOne)
	// addOneLL = AddOneBrute(addOneLL)
	addOneLL = AddOneOptimal(addOneLL)
	fmt.Printf("Adding One to the LL: %v\n", LLTraversal(addOneLL))
	
	middleArr := []int{2,9,1,4,0,4}
	middleLL := ArrayToLinkedList(middleArr)
	// middleLL = MiddleOfLL(middleLL)
	// fmt.Printf("Middle Of LL: %d\n", middleLL.Data)
	
	removeMid := DeleteMiddleLL(middleLL)
	fmt.Printf("Remove Middle LL: %v\n", LLTraversal(removeMid))
	
	plaindromeArr := []int{1,2,3,2,1}
	palindromeLL := ArrayToLinkedList(plaindromeArr)
	fmt.Printf("Is Palindrome LL: %t\n", PalindromeLL(palindromeLL))
		

}
