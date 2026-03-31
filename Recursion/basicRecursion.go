package recursion

func GenerateParenthesis(n int) []string{
	var result []string
	current := make([]byte, 0, 2*n)
	generateParenthesisHelper(current, 0, 0, n, &result)
	
	return result
}

func generateParenthesisHelper(current []byte, open, close, n int, result *[]string){
	if open == n && close == n {
		*result = append(*result, string(current))
		return
	}	
	
	if open < n {
		current = append(current, '(')
		generateParenthesisHelper(current, open + 1, close, n, result)
		current = current[:len(current) - 1]
	}
	
	if close < open {
		current = append(current, ')')
		generateParenthesisHelper(current, open, close + 1, n, result)
		current = current[:len(current) - 1]
	}
}

func PowerSet(arr []int) [][]int{
	var result [][]int
	var current []int
	powerSetHelper(0, current, &result, arr)
	
	return result
}

func powerSetHelper(startIndex int, current []int, result *[][]int, arr []int){
	combination := make([]int, len(current))
	copy(combination, current)
	*result = append(*result, combination)
	
	for i := startIndex; i < len(arr); i++{
		current = append(current, arr[i])
		powerSetHelper(i + 1, current, result, arr)
		current = current[:len(current) - 1]
	}
}
