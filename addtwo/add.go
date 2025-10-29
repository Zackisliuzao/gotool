package addtwo

// AddTwo 泛型加法函数
func AddTwo[T interface {
	~int | ~int32 | ~int64 | ~float32 | ~float64
}](a, b T) T {
	return a + b
}
