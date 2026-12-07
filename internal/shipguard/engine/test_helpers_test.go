package engine

func ptr[T any](value T) *T {
    return &value
}
