package main

import (
	"DSPractice/ArraysRev"
	binarysearch "DSPractice/BinarySearch"
	binarysearchtrees "DSPractice/BinarySearchTrees"
	binarytrees "DSPractice/BinaryTrees"
	greedy "DSPractice/Greedy"
	hashing "DSPractice/Hashing"
	heaps "DSPractice/Heaps"
	linkedlist "DSPractice/LinkedList"
	"DSPractice/Recursion"
	"DSPractice/sorting"
	"fmt"
)

func main() {
	mergeArr := []int{5, 2, 3, 1}
	sorting.MergeSort(mergeArr, 0, len(mergeArr) - 1)
	fmt.Println(mergeArr)
	
	reversePairsArr := []int{2,4,3,5,1}
	fmt.Println(sorting.MergeSortForReversePairs(reversePairsArr, 0, len(reversePairsArr) - 1))
	
	fmt.Printf("Generated Valid Parenthesis: %v\n", recursion.GenerateParenthesis(2))
	fmt.Printf("All Power Sets: %v\n", recursion.PowerSet([]int{1,2,3}))
	
	fmt.Println("================ ARRAYS REVISION ==========================")
	fmt.Printf("Linear Search: %d\n", arraysrev.LinearSearch([]int{1,2,3,4,5}, 6))
	fmt.Printf("Largest Number: %d\n", arraysrev.LargestNumber([]int{3, 3, 0, 99, -40}))
	fmt.Printf("Second Largest: %d\n", arraysrev.SecondLargestElement([]int{10, 10, 10, 10, 10}))
	fmt.Printf("Max Consecutive Ones: %d\n", arraysrev.MaximumConsecutiveOnes([]int{1}))
	rotateLeftArr := []int{1,2,3,4,5}
	arraysrev.RotateLeftArrayByOneGo(rotateLeftArr)
	fmt.Printf("Rotate Array After One Rotation: %v\n", rotateLeftArr)
	rotateLeftArrByK := []int{1,2,3,4,5,6}
	arraysrev.RotateLeftByK(rotateLeftArrByK, 2)
	fmt.Printf("Rotate Array After %d Rotation: %v\n", 2, rotateLeftArrByK)
	
	fmt.Println("================ ARRAYS LOGIC BUILDING ==========================")
	moveZeros := []int{0, 20, 0, -20, 0, 20}
	arraysrev.MoveZerosToEnd(moveZeros)
	fmt.Printf("Move Zeros to End: %v\n", moveZeros)
	fmt.Printf("Remove Duplicates in Sorted Array: %d\n", arraysrev.RemoveDuplicates([]int{0, 0, 3, 3, 5, 6}))
	fmt.Printf("Missing Number: %d\n", arraysrev.FindMissingNumber([]int{0, 2, 3, 1, 4}))
	fmt.Printf("Union: %v\n", arraysrev.UnionOfTwoArrays([]int{3, 4, 6, 7, 9, 9}, []int{1, 5, 7, 8, 8}))
	fmt.Printf("Intersection: %v\n", arraysrev.IntersectionOfTwoArrays([]int{1, 2, 2, 3, 5}, []int{1, 2, 7}))
	
	fmt.Println("================ ARRAYS MEDIUM ==========================")
	fmt.Printf("Majority Element: %d\n", arraysrev.MajorityElement([]int{7, 0, 0, 1, 7, 7, 2, 7, 7}))
	fmt.Printf("Majority Element Optimal: %d\n", arraysrev.MajorityElementOptimal([]int{7, 0, 0, 1, 7, 7, 2, 7, 7}))
	
	fmt.Printf("Leaders: %v\n", arraysrev.Leaders([]int{1, 2, 5, 3, 1, 2}))
	fmt.Printf("Spiral Traversal: %v\n", arraysrev.PrintMatrixSpiral([][]int{{1,2,3},{4,5,6},{7,8,9}}))
	arraysrev.RotateMatrix([][]int{{1,2,3},{4,5,6},{7,8,9}})
	
	fmt.Printf("Two Sum: %v\n", arraysrev.TwoSum([]int{1, 3, 5, -7, 6, -3}, 0))	
	
	fmt.Printf("Three Sum Better: %v\n", arraysrev.ThreeSum([]int{2, -2, 0, 3, -3, 5}))
	fmt.Printf("Four Sum: %v\n", arraysrev.FourSum([]int{1, -2, 3, 5, 7, 9}, 7))
	
	arraysrev.SortZeroOneTwo([]int{1, 0, 2, 1, 0})
	arraysrev.SortZeroOneTwoDutch([]int{1, 0, 2, 1, 0})
	
	fmt.Printf("Kadane Algorithm: %d\n", arraysrev.KadaneAlgorithm([]int{-2, -3, -7, -2, -10, -4}))
	
	arraysrev.NextPermutation([]int{1,2,3})
	arraysrev.NextPermutationOptimal([]int{1,5,1})
	
	fmt.Println("================ ARRAYS HARD ==========================")
	fmt.Printf("Majority Element2: %v\n", arraysrev.MajorityElement2([]int{1, 2, 1, 1, 3, 2, 2}))
	fmt.Printf("Majority Element2: %v\n", arraysrev.MajorityElementOptimalVoting([]int{1, 2, 1, 1, 3, 2, 2}))
	fmt.Printf("Missing & Repeated Number: %v\n", arraysrev.FindMissingRepeatingNumber([]int{1, 2, 3, 6, 7, 5, 7}))
	fmt.Printf("Missing & Repeated Number: %v\n", arraysrev.FindMissingRepeatingNumberOptimal([]int{1, 2, 3, 6, 7, 5, 7}))
	
	fmt.Printf("Count Conversions: %d\n", arraysrev.NumberOfInversions([]int{5,4,3,2,1}))
	fmt.Printf("Reverse Pairs: %d\n", arraysrev.ReversePairs([]int{6, 4, 4, 2, 2}))
	
	fmt.Printf("Maximum Product: %d\n", arraysrev.MaxProduct([]int{1, -2, 3, 4, -4, -3}))
	
	arraysrev.MergeTwoSortedArray([]int{1,4,7,8,10,0,0,0}, []int{2,3,9}, 5, 3)
	arraysrev.MergeTwoSortedArrayBetter([]int{1,4,7,8,10,0,0,0}, []int{2,3,9}, 5, 3)
	
	fmt.Println("================ HASHING ==========================")
	fmt.Printf("Longest Consective Sequence Brute Force: %d\n", hashing.LongestConsecutiveSequenceBrute([]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}))
	fmt.Printf("Longest Consective Sequence Better: %d\n", hashing.LongestConsecutiveSequenceBetter([]int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1}))
	fmt.Printf("Longest Consective Sequence Optimal: %d\n", hashing.LongestConsecutiveSequenceOptimal([]int{100, 4, 200, 1, 3, 2}))
	
	fmt.Printf("Longest Subarray With Sum K: %d\n", hashing.LongestSubarrySumK([]int{10, 5, 2, 7, 1, 9}, 15))

	
	fmt.Printf("Count Subarrays with Given Sum: %d\n", hashing.CountSubarraySum([]int{3, 1, 2, 4}, 6))
	
	fmt.Printf("Group Anagrams: %v\n", hashing.GroupAnagramsBruteForce([]string{"eat","tea","tan","ate","nat","bat"}))
	fmt.Printf("Group Anagrams: %v\n", hashing.GroupAnagrams([]string{"eat","tea","tan","ate","nat","bat"}))
	
	fmt.Println("================ BINARY SEARCH FUNDAMENTALS ==========================")
	fmt.Printf("Binary Search: %d\n", binarysearch.Search([]int{-9109,-6888,-5296,-3183,-1570,-1423,-1186,-380,813,2988,3213,3497,3695,4774,5519,6119,6708,9245,9371,9434,9517}, -3183))
	fmt.Printf("Lower Bound: %d\n", binarysearch.LowerBound([]int{3,5,8,15,19}, 2))
	fmt.Printf("Upper Bound: %d\n", binarysearch.UpperBound([]int{3,5,8,15,19}, 3))
	
	fmt.Printf("Ceil & Floor: %v\n", binarysearch.GetFloorCeil([]int{3, 4, 4, 7, 8, 10}, 5))
	fmt.Printf("First Last Occurence: %v\n", binarysearch.GetFirstLastOccurence([]int{5, 7, 7, 8, 8, 10}, 8))
	
	fmt.Println("================ BINARY SEARCH ON ANSWERS ==========================")
	fmt.Printf("Square Root: %d\n", binarysearch.FloorSqrt(50))
	fmt.Printf("Nth Root: %d\n", binarysearch.NthRoot(4, 81))
	
	fmt.Printf("Smallest Divisor: %d\n", binarysearch.FindSmallestDivisor([]int{8,4,2,3}, 10))
	fmt.Printf("Koko Bananas: %d\n", binarysearch.KokoEatingBananas([]int{25, 12, 8, 14, 19}, 5))
	fmt.Printf("M Bouquets: %d\n", binarysearch.MBouquets([]int{7, 7, 7, 7, 13, 11, 12, 7}, 2, 3))
	fmt.Printf("Aggressive Cows: %d\n", binarysearch.AggressiveCows([]int{4, 2, 1, 3, 6}, 2))
	fmt.Printf("Allocate Books: %d\n", binarysearch.BookAllocationProblem([]int{12, 34, 67, 90}, 2))
	fmt.Printf("Peak Element: %d\n", binarysearch.PeakElement([]int{1, 2, 1, 3, 5, 6, 4}))
	fmt.Printf("Median of Two Sorted Arrays: %.2f\n", binarysearch.MedianTwoSortedArrays([]int{2,4,6}, []int{1,3,5}))
	fmt.Printf("Kth Element of Two Sorted Arrays: %d\n", binarysearch.KthElement([]int{100, 112, 256, 349, 770}, []int{72, 86, 113, 119, 265, 445, 892}, 7))
	fmt.Printf("Largest Sum Subarray: %d\n", binarysearch.LargestSumSubArray([]int{1,2,3,4,5}, 2))

	fmt.Println("================ 2D BINARY SEARCH ==========================")
	fmt.Printf("Row with Max1: %d\n", binarysearch.RowWithMax1([][]int{{0,0}, {0,0}}))
	fmt.Printf("Median 2D: %d\n", binarysearch.FindMedian2D([][]int{{1,3,8}, {2,3,4}, {1,2,5}}))
	
	fmt.Println("================ RECURSION IMPLMENTATION ==========================")
	fmt.Printf("Power: %.4f\n", recursion.Power(2.0000, -2))
	fmt.Printf("Generating Parenthesis: %v\n", recursion.GenerateParenthesisNew(3))
	fmt.Printf("Generating Parenthesis Simplified: %v\n", recursion.GenerateParenthesisSimplified(3))
	fmt.Printf("Power Set Simplified: %v\n", recursion.PowerSetSimplified([]int{1,2,3}))
	fmt.Printf("Subseqence Sum K: %t\n", recursion.SubsequenceSumK([]int{1,2,3,4,5}, 8))
	fmt.Printf("Subseqence Count Sum K: %d\n", recursion.SubsequenceCountK([]int{4, 9, 2, 5, 1}, 10))
	
	fmt.Printf("Combination Sum: %v\n", recursion.CombinationSum([]int{2,3,5,4}, 7))
	fmt.Printf("Combination Sum2: %v\n", recursion.CombinationSum2([]int{2, 1, 2, 7, 6, 1, 5}, 8))
	
	fmt.Printf("Subset Sum 1 : %v\n", recursion.SubsetSum1([]int{2,3}))
	fmt.Printf("Subsets: %v\n", recursion.Subsets2([]int{1,2,2}))
	
	fmt.Printf("Permutation using Used Array: %v\n", recursion.PermutationUsingUsed([]int{1,2,3}))
	fmt.Printf("Permutation using Used Array: %v\n", recursion.PermutationUsingUsedWithoutDuplicates([]int{1,2,2}))
	
	
	fmt.Printf("Permutation using Swap: %v\n", recursion.PermutationsUsingSwap([]int{1,2,3}))

	
	fmt.Println("================ HARD RECURSION ==========================")
	fmt.Printf("Letter Combination: %v\n", recursion.LetterCombination("23"))
	fmt.Printf("Palindrome Paritioning: %v\n", recursion.PalindromePartitioning("aabaa"))
	
	fmt.Printf("Word Search: %t\n", recursion.WordSearch([][]byte{
			{'A', 'B', 'C', 'E'},
			{'S', 'F', 'C', 'S'},
			{'A', 'D', 'E', 'E'},
		}, "ABCCED"))
	
	fmt.Printf("NQueens Intuitive: %v\n", recursion.NqueensIntuitive(4))
	fmt.Printf("NQueens Optimal: %v\n", recursion.NQueensOptimal(4))
	
	fmt.Println("================ SINGLE LINKED LIST BASICS ==========================")
	linkedlist.BasicsMain()
	fmt.Println("================ DOUBLY LINKED LIST BASICS ==========================")
	linkedlist.BasicDLLMain()
	fmt.Println("================ LINKED LIST MEDIUM ==========================")
	linkedlist.LogicLinkedListMain()
	fmt.Println("================ LINKED LIST HARD ==========================")
	linkedlist.HardLLMain()
	
	fmt.Println("================ EASY GREEDY ==========================")
	fmt.Printf("Assign Cookies Greedy: %d\n",greedy.AssignCookiesBrute([]int{1,2}, []int{1,2,3}))
	fmt.Printf("Assign Cookies Optimal: %d\n",greedy.AssignCookiesOptimal([]int{4, 5, 1}, []int{6, 4, 2}))

	fmt.Println("================ BINARY TREES ==========================")
	binarytrees.TraversalMain()
	binarytrees.MediumBTMain()
	binarytrees.HardBTMain()

	fmt.Println("================ BINARY SEARCH TREES ==========================")
	binarysearchtrees.BinarySearchTreesConecptMain()
	binarysearchtrees.BSTPracticeMain()

	fmt.Println("================ BASIC HEAPS ==========================")
	heaps.BasicsHeapMain()
}
