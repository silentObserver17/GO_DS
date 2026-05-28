package heaps

import (
	"container/heap"
)

type PQ[T any] struct {
	data []T
	less func(a, b T) bool
}

func NewPQ[T any](less func(a,b T) bool) *PQ[T] {
	pq := &PQ[T]{less:less}
	heap.Init(pq)

	return pq
}

func (pq *PQ[T]) Len() int { return len(pq.data) }
func (pq *PQ[T]) Less(i, j int) bool { return pq.less(pq.data[i], pq.data[j]) }
func (pq *PQ[T]) Swap(i, j int) { pq.data[i], pq.data[j] = pq.data[j], pq.data[i] }
func (pq *PQ[T]) Push(x any) { pq.data = append(pq.data, x.(T)) }
func (pq *PQ[T]) Pop() any {
	old := pq.data
	n := len(old)
	val := old[n - 1]
	pq.data = old[:n-1]
	return val
}

func (pq *PQ[T]) HPush(val T) { heap.Push(pq, val) }
func (pq *PQ[T]) HPoll() T { return heap.Pop(pq).(T) }
func (pq *PQ[T]) Peek() T { return pq.data[0] }