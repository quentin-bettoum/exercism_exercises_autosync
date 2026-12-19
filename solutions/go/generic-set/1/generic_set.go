package genericset

// Implement Set[T comparable] as a map[T]struct{}.
type Set[T comparable] map[T]struct{}

func NewSet[T comparable]() Set[T] {
	return Set[T]{}
}

// Add an element to a Set.
func (s Set[T]) Add(elem T) {
	s[elem] = struct{}{}
}

// Check if an element is in a Set.
func (s Set[T]) Contains(elem T) bool {
	_, found := s[elem]
	return found
}

// Check if two sets have the same elements.
func (s Set[T]) Equals(other Set[T]) bool {
	for v := range s {
		if !other.Contains(v) {
			return false
		}
	}

	for v := range other {
		if !s.Contains(v) {
			return false
		}
	}

	return true
}
