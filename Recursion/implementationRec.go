package recursion

// 2 ^ 10 ==> 2 ^ 5 * 2 ^ 5 ==> 2 * 2 ^ 4 ==> 2 ^ 2 * 2 ^ 2 => 2 ^ 1 * 2 * 1
func Power(x float64, n int) float64 {
	if n < 0 {
		x = 1/x
		n = -n
	}
	
	return powerHelper(x, n)
}

func powerHelper(x float64, n int) float64 {
	if n == 0 {
		return 1
	}

	half := powerHelper(x, n/2)
	
	if n % 2 == 0 {
		return half * half
	}else {
		return x * half * half
	}
}

func GenerateParenthesisNew(n int) []string {
	var result []string
	current := make([]rune, 0, 2 * n)
	
	generateParenthesisNewHelper(current, 0, 0, n, &result)
	
	return result
}

func generateParenthesisNewHelper(current []rune, open , close int, n int, result *[]string) {
	if open == n && close == n {
		*result = append(*result, string(current))
		return
	}
	
	if open < n {
		current = append(current, '(')
		generateParenthesisNewHelper(current, open + 1, close, n, result)
		current = current[:len(current) - 1]
	}
	
	if close < open {
		current = append(current, ')')
		generateParenthesisNewHelper(current, open, close + 1, n , result)
		current = current[:len(current) - 1]
	}
}

func GenerateParenthesisSimplified(n int) []string {
	var result []string
	current := make([]rune, 2 * n)
	
	var backtrack func(pos, open, close int)
	
	backtrack = func(pos, open, close int) {
		if pos == 2 * n || (open == n && close == n) {
			result = append(result, string(current))
			return
		}
		
		if open < n {
			current[pos] = '('
			backtrack(pos + 1, open + 1, close)
		}
		
		if close < open {
			current[pos] = ')'
			backtrack(pos + 1, open , close + 1)
		}
	}
	
	backtrack(0, 0, 0)
	
	return result
}

func PowerSetSimplified(nums []int) [][]int {
	var result [][]int
	var current []int
	
	var backtrack func(index int)
	
	backtrack = func(index int) {
		temp := make([]int, len(current))
		copy(temp, current)
		result = append(result, temp)
		
		for i := index; i < len(nums); i++ {
			current = append(current, nums[i])
			backtrack(i + 1)
			current = current[:len(current) - 1]
		}
	}
	
	backtrack(0)
	
	return result
}

func SubsequenceSumK(nums []int, k int) bool {
	return subsequenceSumHelper(nums, len(nums) - 1, k)
}

func subsequenceSumHelper(nums []int, index int, target int) bool {
	if index < 0 {
		return target == 0
	}
	
	skip := subsequenceSumHelper(nums, index - 1, target)
	take := false
	if target >= nums[index] {
		take = subsequenceSumHelper(nums, index - 1, target - nums[index])		
	}
	
	return take || skip
}

func SubsequenceCountK(nums[]int, k int) int {
	return subsequenceCountKHelper(nums, len(nums)-1, k)
}

func subsequenceCountKHelper(nums []int, index, target int) int {
	if index < 0 {
		if target == 0 {
			return 1
		}
		return 0
	}
	
	skip := subsequenceCountKHelper(nums, index - 1, target)
	take := 0
	if target >= nums[index] {
		take = subsequenceCountKHelper(nums, index - 1, target - nums[index])
	}
	
	return skip + take
}
