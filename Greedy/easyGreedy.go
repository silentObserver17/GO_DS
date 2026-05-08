package greedy

import "sort"

func AssignCookiesBrute(Student, Cookie []int) int {
	sort.Ints(Student)
	sort.Ints(Cookie)
	
	used := make([]bool, len(Cookie))
	count := 0
	
	for i := range len(Student) {
		for j := range len(Cookie) {
			if !used[j] && Student[i] <= Cookie[j]{
				used[j] = true
				count++
				break;
			}
		}
	}
	
	return count
}

func AssignCookiesOptimal(Student, Cookie []int) int {
	sort.Ints(Student)
	sort.Ints(Cookie)
	count := 0
	i, j := 0, 0
	
	for i < len(Student) && j < len(Cookie) {
		if Student[i] <= Cookie[j] {
			count++
			i++
			j++
		} else {
			j++
		}
	}
	
	return count
}

// [5, 5, 10, 5, 20]
// i = 0; total5 = 1
// i = 1; total5 = 2
// i = 3; we got 10 here so we need to return 5 => total5 = 1 & total10 = 1
// i = 4; again 5 so total5 = 2 & total10 = 1
// i = 5; now we have 20 so we need to return 15 => total5 = 1 & total10 = 0 & total20 = 1
func LemonadeChange(bills []int) bool {
	five := 0
	ten := 0
	
	for _, bill := range bills {
		if bill == 5 {
			five++
		} else if bill == 10 {
			if five == 0 {
				return false
			}else {
				five--
				ten++
			}
		} else if bill == 20 {
			if ten > 0 && five > 0 {
				ten--
				five--
			} else if five >= 3 {
				five = five - 3
			}else {
				return false
			}
		}
	}
	
	return true
}