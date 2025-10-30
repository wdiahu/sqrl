package sqrl

import "testing"

type SimpleStruct struct {
	ID   int
	Name string
	Age  int
}

func Benchmark_SelectStruct(b *testing.B) {
	s := SimpleStruct{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 重复调用，验证缓存效果
		SelectFromStruct(&s)
	}
}

func Benchmark_Select(b *testing.B) {
	b.ResetTimer()
	fields := []string{"ID", "Name", "Age"}
	for i := 0; i < b.N; i++ {
		// 手写字段，仅作对比
		Select(fields...)
	}
}
