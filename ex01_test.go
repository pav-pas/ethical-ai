package ethicalai

import (
	"math/rand"
	"os"
	"runtime/debug"
	"slices"
	"testing"
)

// TestMain уменьшает лимит стека: было 1 ГБ, стало 256 МБ.
// Так бесконечная рекурсия в buggy-версии падает быстро.
// Большой тест тоже проверяет запас по стеку жёстче, чем по умолчанию.
func TestMain(m *testing.M) {
	debug.SetMaxStack(256 << 20)
	os.Exit(m.Run())
}

// build собирает связный список из среза: []int{3, 1} -> 3 -> 1.
func build(vals []int) *NodeI {
	var head *NodeI
	// Идём от конца списка, каждый новый узел ставим в голову.
	for i := len(vals) - 1; i >= 0; i-- {
		head = &NodeI{Data: vals[i], Next: head}
	}
	return head
}

// toSlice переводит список обратно в срез, чтобы удобно сравнивать результат.
func toSlice(l *NodeI) []int {
	out := []int{}
	for ; l != nil; l = l.Next {
		out = append(out, l.Data)
	}
	return out
}

// TestListSort - крайние случаи. Ожидаемый ответ считает стандартный slices.Sort.
func TestListSort(t *testing.T) {
	cases := map[string][]int{
		"empty":      {},
		"single":     {42},
		"two":        {2, 1}, // на этом случае buggy-версия падает
		"three":      {3, 1, 2},
		"sorted":     {1, 2, 3, 4, 5},
		"reversed":   {5, 4, 3, 2, 1},
		"duplicates": {3, 1, 3, 1, 2, 2},
		"negatives":  {0, -5, 7, -1, -5},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			want := slices.Clone(in)
			slices.Sort(want)
			got := toSlice(ListSort(build(in)))
			if !slices.Equal(got, want) {
				t.Fatalf("ListSort(%v) = %v, want %v", in, got, want)
			}
		})
	}
}

// TestListSortRandom - случайные списки длиной от 0 до 199.
// Фиксированный seed (1) делает тест воспроизводимым.
func TestListSortRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for n := 0; n < 200; n++ {
		in := make([]int, n)
		for i := range in {
			in[i] = r.Intn(50) - 25
		}
		want := slices.Clone(in)
		slices.Sort(want)
		if got := toSlice(ListSort(build(in))); !slices.Equal(got, want) {
			t.Fatalf("n=%d: got %v, want %v", n, got, want)
		}
	}
}

// TestListSortLarge проверяет утверждение ИИ, что рекурсивный merge переполнит стек
// на длинных списках. 1 000 000 узлов в обратном порядке при лимите стека 256 МБ.
func TestListSortLarge(t *testing.T) {
	const n = 1_000_000
	in := make([]int, n)
	for i := range in {
		in[i] = n - i
	}
	got := toSlice(ListSort(build(in)))
	if !slices.IsSorted(got) || len(got) != n {
		t.Fatalf("large list not sorted")
	}
}
