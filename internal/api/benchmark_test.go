package api

import "testing"

func BenchmarkUniqueNumbers(b *testing.B) {
	numbers := make([]int, 5000)
	for i := range numbers {
		numbers[i] = i % 500
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = unique(numbers)
	}
}
