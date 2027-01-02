package mahjong

import (
	"reflect"
	"slices"
	"testing"
)

func TestIndexes_Sort(t *testing.T) {
	var indexes = Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}
	indexes.Sort()
	if !slices.IsSorted(indexes) {
		t.Fatal("indexes not sorted")
	}
}

func BenchmarkIndexes_Sort(b *testing.B) {
	var indexes = Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		indexes.Sort()
	}
}

func TestIndexes_MakeUsed(t *testing.T) {
	var indexes = Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}
	indexes.Mark(5, 6, 7)
	if u := indexes.UnmarkedCount(); u != len(indexes)-3 {
		t.Fatalf("unused: %v", u)
	}
	indexes.Reset()
	if u := indexes.UnmarkedCount(); u != len(indexes) {
		t.Fatalf("unused: %v", u)
	}
	if !reflect.DeepEqual(indexes, Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}) {
		t.Fatalf("not equal")
	}
}

func BenchmarkIndexes_UnusedCount(b *testing.B) {
	var indexes = Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		indexes.UnmarkedCount()
	}
}

func TestIndexes_Unused(t *testing.T) {
	indexes := Indexes{2, 3, 3, 4, 5}
	check := func(want [3]IndexInfo, n int) {
		t.Helper()
		got, count := indexes.UnmarkedSequence()
		if got != want || count != n {
			t.Fatalf("sequence = %v, %d; want %v, %d", got, count, want, n)
		}
	}
	first := [3]IndexInfo{{2, 0}, {3, 1}, {4, 3}}
	check(first, 3)
	indexes.Mark(1)
	check([3]IndexInfo{{2, 0}, {3, 2}, {4, 3}}, 3)
	indexes.Mark(2)
	check([3]IndexInfo{{2, 0}}, 1)
	indexes.Reset()
	check(first, 3)
}

func BenchmarkIndexes_Unused(b *testing.B) {
	var indexes = Indexes{2, 3, 87, 5, 2, 2, 2, 1, 74, 29, 39, 56, 23, 91}
	for i := 5; i < len(indexes); i++ {
		if i%2 == 0 {
			continue
		}
		indexes.Mark(i)
	}
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		indexes.UnmarkedSequence()
	}
}
