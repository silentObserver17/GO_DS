package graphs

import (
	"slices"
	"strings"
)

func CycleDetectionDirected(V int, adj [][]int) bool {
	vis := make([]bool, V)
	pathVis := make([]bool, V)

	var dfs func(int) bool

	dfs = func(node int) bool {
		vis[node] = true
		pathVis[node] = true

		for _, it := range adj[node] {
			if !vis[it] {
				if dfs(it) {
					return true
				}
			}else if pathVis[it] {
				return true
			}
		}

		pathVis[node] = false
		return false
	}

	for i := 0; i < V; i++ {
		if !vis[i] {
			if dfs(i) {
				return true
			}
		}
	}

	return false
}

func TopoSortDFS(V int, adj [][]int) []int {
	vis := make([]bool, V)
	
	topo := make([]int, 0, V)

	var dfs func(int) 

	dfs = func(node int) {
		vis[node] = true

		for _, it := range adj[node] {
			if !vis[it] {
				dfs(it)
			}
		}

		topo = append(topo, node)
	}
	
	for i := 0; i < V; i++ {
		if !vis[i] {
			dfs(i)
		}
	}

	slices.Reverse(topo)

	return topo
}

func KahnAlgorithm(V int, adj [][]int) []int {
	inDegree := make([]int, V)

	for i := 0; i < V; i++ {
		for _, val := range adj[i] {
			inDegree[val]++
		}
	}

	var que []int
	
	for i := 0; i < V; i++ {
		if inDegree[i] == 0 {
			que = append(que, i)
		}
	}

	var ans []int

	for len(que) != 0 {
		node := que[0]
		que = que[1:]

		ans = append(ans, node)
			
		for _, val := range adj[node] {
			inDegree[val]--

			if inDegree[val] == 0 {
				que = append(que, val)
			}
		}
	}

	return ans
}

func CourseSchedule1(numCourses int, prerequisistes [][]int) bool {
	adj := make([][]int, numCourses)

	for _, pre := range prerequisistes {
		u := pre[0]
		v := pre[1]

		adj[v] = append(adj[v], u)
	}

	var topoSort func() []int

	topoSort = func()[]int {
		inDegree := make([]int, numCourses)

		for i := 0; i < numCourses; i++ {
			for _, val := range adj[i] {
				inDegree[val]++
			}
		}

		var que []int
		ans := make([]int, numCourses)
		index := 0

		for i := 0; i < numCourses; i++ {
			if inDegree[i] == 0 {
				que = append(que, i)
			}
		}
		
		for len(que) != 0 {
			element := que[0]
			que = que[1:]

			ans[index] = element 
			index++
			
			for _, val := range adj[element] {
				inDegree[val]--

				if inDegree[val] == 0 {
					que = append(que, val)
				}
			}
		}

		return ans[0:index]
	}

	ans := topoSort()

	if len(ans) != numCourses {
		return false
	} 

	return true
}

func CourseSchedule2(numCourses int, prerequisites [][]int) []int {
	adj := make([][]int, numCourses)

	for _, pre := range prerequisites {
		u := pre[0]
		v := pre[1]

		adj[v] = append(adj[v], u)
	}

	var topoSort func() []int

	topoSort = func()[]int {
		inDegree := make([]int, numCourses)

		for i := 0; i < numCourses; i++ {
			for _, val := range adj[i] {
				inDegree[val]++
			}
		}

		var que []int
		ans := make([]int, numCourses)
		index := 0

		for i := 0; i < numCourses; i++ {
			if inDegree[i] == 0 {
				que = append(que, i)
			}
		}
		
		for len(que) != 0 {
			element := que[0]
			que = que[1:]

			ans[index] = element 
			index++
			
			for _, val := range adj[element] {
				inDegree[val]--

				if inDegree[val] == 0 {
					que = append(que, val)
				}
			}
		}

		return ans[0:index]
	}

	ans := topoSort()

	if len(ans) != numCourses {
		return []int{}
	} 

	return ans
}

func findEventualSafeState(graph [][]int) []int {
	n := len(graph)

	vis := make([]bool, n)
	pathVis := make([]bool, n)
	check := make([]bool, n)

	var dfs func(int) bool

	dfs = func(node int) bool {
		vis[node] = true
		pathVis[node] = true

		for _, neigh := range graph[node] {
			if !vis[neigh] {
				if(dfs(neigh)){
					return true
				}
			}else if pathVis[neigh] {
				pathVis[node] = true
				return true
			}
		}

		check[node] = true
		pathVis[node] = false

		return false
	}

	for i := 0; i < n; i++ {
		if !vis[i] {
			dfs(i)
		}
	}

	var ans []int

	for index, val := range check {
		if val {
			ans = append(ans, index)
		}
	}

	return ans
}

func SafeStateKahn(graph [][]int) []int {
	n := len(graph)
	
	adjRev := make([][]int, n)

	for u := 0; u < n; u++ {
		for _, v := range graph[u] {
			adjRev[v] = append(adjRev[v], u)
		}
	}

	var topoSort func() []int

	topoSort = func()[]int {
		outDegree := make([]int, n)

		for i := 0; i < n; i++ {
			for _, val := range adjRev[i] {
				outDegree[val]++
			}
		}

		var que []int
		ans := make([]int, n)
		index := 0

		for i := 0; i < n; i++ {
			if outDegree[i] == 0 {
				que = append(que, i)
			}
		}
		
		for len(que) != 0 {
			element := que[0]
			que = que[1:]

			ans[index] = element 
			index++
			
			for _, val := range adjRev[element] {
				outDegree[val]--

				if outDegree[val] == 0 {
					que = append(que, val)
				}
			}
		}

		return ans[0:index]
	}

	ans := topoSort()

	slices.Sort(ans)

	return ans
}

func AlienDictionary(N, K int, dict []string) string {
	adj := make([][]int, K)

	for i := 0; i < N -1; i++ {
		s1 := dict[i]
		s2 := dict[i + 1]

		l := min(len(s1), len(s2))
		
		if len(s1) > len(s2) && s1[:l] == s2[:l] {
			return ""
		}

		for j := range l {
			if s1[j] != s2[j] {
				u := int(s1[j] - 'a')
				v := int(s2[j] - 'a')

				adj[u] = append(adj[u], v)
				break
			}
		}
	}

	var topoSort func() []int

	topoSort = func() []int {
		inDegree := make([]int, K)

		for i := 0; i < K; i++ {
			for _, it := range adj[i] {
				inDegree[it]++
			}
		}

		var que []int
		var ans []int
		
		for i := 0; i < K; i++ {
			if(inDegree[i] == 0){
				que = append(que, i)
			}
		}

		for len(que) != 0 {
			node := que[0]
			que = que[1:]

			ans = append(ans, node)

			for _, it := range adj[node] {
				inDegree[it]--

				if inDegree[it] == 0 {
					que = append(que, it)
				}
			}
		}

		return ans
	}

	ans := topoSort()

	var sb strings.Builder

	for _, ch := range ans {
		sb.WriteByte(byte(ch) + 'a')
		sb.WriteByte(' ')
	}

	return sb.String()
}