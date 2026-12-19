package linkedlist

import "errors"

type List[T comparable] struct {
	head, tail *Node[T]
	size       int
}

type Node[T comparable] struct {
	Value      T
	next, prev *Node[T]
}

var errEmptyList = errors.New("list is empty")

func NewList[T comparable](elements ...T) *List[T] {
	list := &List[T]{}

	for _, v := range elements {
		list.Push(v)
	}

	return list
}

func (n *Node[T]) Next() *Node[T] {
	return n.next
}

func (n *Node[T]) Prev() *Node[T] {
	return n.prev
}

// Unshift inserts value at the front of the list.
func (l *List[T]) Unshift(v T) {
	newNode := &Node[T]{Value: v, next: l.head}

	if l.head != nil {
		l.head.prev = newNode
	} else {
		l.tail = newNode
	}

	l.head = newNode
	l.size++
}

// Push inserts the value at the back of the list.
func (l *List[T]) Push(v T) {
	newNode := &Node[T]{Value: v}

	if l.isEmpty() {
		l.head, l.tail = newNode, newNode
	} else {
		newNode.prev = l.tail
		l.tail.next = newNode
		l.tail = newNode
	}

	l.size++
}

// Shift removes the value from the front of the list and return it.
func (l *List[T]) Shift() (zeroValue T, _ error) {
	if l.isEmpty() {
		return zeroValue, errEmptyList
	}

	value := l.head.Value
	l.head = l.head.next
	l.size--

	if l.head == nil {
		l.tail = nil
	} else {
		l.head.prev = nil
	}

	return value, nil
}

// Pop removes the value from the back of the list and return it.
func (l *List[T]) Pop() (zeroValue T, _ error) {
	if l.isEmpty() {
		return zeroValue, errEmptyList
	}

	value := l.tail.Value
	l.tail = l.tail.prev
	l.size--

	if l.tail == nil {
		l.head = nil
	} else {
		l.tail.next = nil
	}

	return value, nil
}

// Reverse reverses the list.
func (l *List[T]) Reverse() {
	for current := l.head; current != nil; current = current.prev {
		current.prev, current.next = current.next, current.prev
	}

	l.head, l.tail = l.tail, l.head
}

// First returns the head of the list.
func (l *List[T]) First() *Node[T] {
	return l.head
}

// Last returns the tail of the list.
func (l *List[T]) Last() *Node[T] {
	return l.tail
}

// Count returns the length of the list.
func (l *List[T]) Count() (count int) {
	return l.size
}

// Delete removes the first node in a list with a given value.
// Returns true if a node was removed.
func (l *List[T]) Delete(v T) bool {
	for current := l.head; current != nil; current = current.next {
		if current.Value == v {
			l.size--

			if current == l.head {
				l.head = current.next
			}
			if current == l.tail {
				l.tail = current.prev
			}

			if current.prev != nil {
				current.prev.next = current.next
			}
			if current.next != nil {
				current.next.prev = current.prev
			}

			return true
		}
	}
	return false
}

func (l *List[T]) isEmpty() bool {
	return l.size == 0
}
