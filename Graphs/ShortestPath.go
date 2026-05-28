package graphs

import "math"

func ShortestPathUndirected(edges [][]int, N, M, src int) []int {
	adj := make([][]int, N) 

	for i := 0; i < M; i++ {
		u := edges[i][0]
		v := edges[i][1]

		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	var que []int
	dist := make([]int, N)

	for i := range dist {
		dist[i] = math.MaxInt32
	}
	
	dist[src] = 0
	que = append(que, src)

	for len(que) != 0 {
		node := que[0]
		que  = que[1:]

		for _, neigh := range adj[node] {
			if dist[node] != math.MaxInt32 && dist[node] + 1 < dist[neigh] {
				dist[neigh] = dist[node] + 1
				que = append(que, neigh)
			}
		}
	}

	for i := range dist{
		if dist[i] == math.MaxInt32 {
			dist[i] = -1
		}
	}

	return dist	
}

type pair struct{
	node int
	weight int
}

func ShortestPathDAG(n , m int, edges [][]int) []int {
	adj := make([][]pair, n)

	for i := 0; i < m; i++ {
		u := edges[i][0]
		v := edges[i][1]
		w := edges[i][2]

		adj[u] = append(adj[u], pair{node: v, weight: w})
	}

	var topoSort func() []int 
	topoSort = func() []int {
		inDegree := make([]int, n)

		for i := 0; i < n; i++ {
			for _, it := range adj[i] {
				inDegree[it.node]++
			}
		}

		var que []int
		var ans []int
		
		for i := 0; i < n; i++ {
			if(inDegree[i] == 0){
				que = append(que, i)
			}
		}

		for len(que) != 0 {
			node := que[0]
			que = que[1:]

			ans = append(ans, node)

			for _, it := range adj[node] {
				inDegree[it.node]--

				if inDegree[it.node] == 0 {
					que = append(que, it.node)
				}
			}
		}

		return ans
	}

	topo := topoSort()

	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt32
	}

	dist[0] = 0

	for _, node := range topo {
		if dist[node] == math.MaxInt32 {
			continue
		}
		
		for _, neigh := range adj[node] {
			v := neigh.node
			wt := neigh.weight

			if wt + dist[node] < dist[v] {
				dist[v] = wt + dist[node]
			}
		}
	}

	for i := 0; i < n; i++ {
		if dist[i] == math.MaxInt32 {
			dist[i] = -1
		}
	}

	return dist
}

func ShortestPathDAGDFSTopo(n , m int, edges [][]int) []int {
	adj := make([][]pair, n)

	for i := 0; i < m; i++ {
		u := edges[i][0]
		v := edges[i][1]
		w := edges[i][2]

		adj[u] = append(adj[u], pair{node: v, weight: w})
	}

	var topo []int
	vis := make([]bool, n)
	
	var topoSort func(node int)
	topoSort = func(node int) {
		vis[node] = true

		for _, neigh := range adj[node] {
			if !vis[neigh.node] {
				topoSort(neigh.node)
			}
		}

		topo = append(topo, node)
	}

	topoSort(0)

	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt32
	}

	dist[0] = 0

	for len(topo) != 0 {
		node := topo[len(topo) - 1]
		topo = topo[:len(topo) - 1]

		if dist[node] == math.MaxInt32 {
			continue;
		}
		
		for _, neigh := range adj[node] {
			v := neigh.node
			wt := neigh.weight

			if wt + dist[node] < dist[v] {
				dist[v] = wt + dist[node]
			}
		}
	}

	for i := 0; i < n; i++ {
		if dist[i] == math.MaxInt32 {
			dist[i] = -1
		}
	}

	return dist
}

func WordLadder(beginWord, endWord string, wordList []string) {
	
}