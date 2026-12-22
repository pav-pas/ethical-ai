//go:build buggy

// Версия, содержащая баг. Собирается только при теге buggy: go test -tags buggy
package ethicalai

// NodeI - узел односвязного списка: значение и указатель на следующий узел.
type NodeI struct {
	Data int
	Next *NodeI
}

// ListSort сортирует список по возрастанию слиянием (merge sort):
// делим список пополам, сортируем каждую половину рекурсивно и сливаем.
func ListSort(l *NodeI) *NodeI {
	// Базовый случай: пустой список или один узел уже отсортированы.
	if l == nil || l.Next == nil {
		return l
	}
	mid := listSortSplit(l)
	return listSortMerge(ListSort(l), ListSort(mid))
}

// listSortSplit должна разрезать список на две половины и вернуть голову второй.
// slow идёт на 1 шаг, fast на 2: когда fast дошёл до конца, slow - в середине.
func listSortSplit(l *NodeI) *NodeI {
	slow := l
	fast := l
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	// БАГ: режем ПОСЛЕ slow. Для списка 2 -> 1 slow встаёт на последний узел,
	// mid = nil, левая половина остаётся 2 -> 1 (те же 2 узла),
	// и ListSort бесконечно вызывает сам себя -> stack overflow.
	mid := slow.Next
	slow.Next = nil
	return mid
}

// listSortMerge сливает два отсортированных списка в один отсортированный.
func listSortMerge(a, b *NodeI) *NodeI {
	// Если один список закончился, остаток другого уже отсортирован.
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	// Берём меньшую голову, её хвост рекурсивно сливаем со вторым списком.
	// Знак <= (не <) сохраняет порядок равных элементов - сортировка устойчивая.
	if a.Data <= b.Data {
		a.Next = listSortMerge(a.Next, b)
		return a
	}
	b.Next = listSortMerge(a, b.Next)
	return b
}
