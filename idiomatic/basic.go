package ds

import (
	"context"
	"errors"
	"fmt"
)

// Package name `ds` (short, lowercase). Public types/functions start uppercase.

// Stack is a generic LIFO stack.
type Stack[T any] struct {
	data []T // unexported: lowercase field
}

// Push adds v to the top.
func (s *Stack[T]) Push(v T) { // receiver `s` from Stack
	s.data = append(s.data, v)
}

// Pop removes and returns the top.
// If empty, returns zero value and ErrEmptyStack.
func (s *Stack[T]) Pop() (T, error) {
	var zero T
	n := len(s.data)
	if n == 0 {
		return zero, ErrEmptyStack
	}
	v := s.data[n-1]
	s.data = s.data[:n-1]
	return v, nil
}

// Top returns the top element without removing it.
func (s *Stack[T]) Top() (T, error) {
	var zero T
	if len(s.data) == 0 {
		return zero, ErrEmptyStack
	}
	return s.data[len(s.data)-1], nil
}

var ErrEmptyStack = errors.New("empty stack")

// FindID returns the index of id in ids or -1 if not found.
// Note the acronym stays caps in the middle: userID, not userId.
func FindID(ids []int, targetID int) int {
	for i, id := range ids {
		if id == targetID {
			return i
		}
	}
	return -1
}

// WithContext shows conventional ctx naming.
func (s *Stack[T]) WithContext(ctx context.Context) error {
	if ctx.Err() != nil {
		return fmt.Errorf("operation canceled: %w", ctx.Err())
	}
	return nil
}
