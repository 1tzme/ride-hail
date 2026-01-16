package specification

type Specification[T any] interface {
	IsSatisfiedBy(candidate T) bool
}
