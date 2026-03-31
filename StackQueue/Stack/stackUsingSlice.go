package stack

import "fmt"

type Stack[T any] struct {
	items []T
}

// New creates and returns a new empty stack.
func New[T any]() *Stack[T]{
	return &Stack[T]{
		items: make([]T, 0, 8), // initial capactiy to reduce reallocations.
	}
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(value T){
	s.items = append(s.items, value)
}


// Pop removes and returns the top element.
// Returns false if the stack is empty.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T // zero value for type T
	if s.isEmpty(){
		return zero, false
	}
	
	top := s.items[len(s.items) - 1]
	s.items = s.items[:len(s.items) - 1]
	return top, true
}

// Peek returns the top element without removing it.
// Returns false if the stack is empty.
func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if s.isEmpty() {
		return zero, false
	}
	
	return s.items[len(s.items) - 1], false
}

func (s *Stack[T]) isEmpty() bool {
	return len(s.items) == 0
}

func (s *Stack[T]) Size() int {
    return len(s.items)
}

func (s *Stack[T]) Clear() {
	s.items = s.items[:0] // keep capacity just reset the length. 
	// alternate: s.items = nil (but lose capacity)
}

// for debugging: String representation
func (s *Stack[T]) String() string {
	if s.isEmpty() {
		return "stack: [] (empty)"
	}
	
	return "stack: " + fmt.Sprint(s.items)
}