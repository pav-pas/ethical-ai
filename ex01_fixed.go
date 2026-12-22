//go:build !buggy

// Исправленная версия. Собирается по умолчанию: go test
package ethicalai

// NodeI - узел односвязного списка: значение и указатель на следующий узел.
type NodeI struct {
	Data int
	Next *NodeI
}

// ListSort сортирует список по возрастанию слиянием (merge sort):
// делим список пополам, сортируем каждую половину рекурсивно и сливаем.
// Сложность O(n log n), узлы не копируются - переставляются указатели.
func ListSort(l *NodeI) *NodeI {
	// Базовый случай: пустой список или один узел уже отсортированы.
	if l == nil || l.Next == nil {
		return l
	}
	mid := listSortSplit(l)
	return listSortMerge(ListSort(l), ListSort(mid))
}

// listSortSplit разрезает список на две половины и возвращает голову второй.
// slow идёт на 1 шаг, fast на 2: когда fast дошёл до конца, slow - в начале второй половины.
func listSortSplit(l *NodeI) *NodeI {
	slow := l
	fast := l
	var prev *NodeI // узел перед slow - последний узел первой половины
	for fast != nil && fast.Next != nil {
		prev = slow
		slow = slow.Next
		fast = fast.Next.Next
	}
	// ИСПРАВЛЕНИЕ: режем ПЕРЕД slow (не после него).
	// Для 2 -> 1: левая половина 2, правая 1 - обе меньше исходного списка,
	// поэтому рекурсия доходит до базового случая.
	// prev не nil: ListSort вызывает split только для 2+ узлов, цикл выполнится хотя бы раз.
	prev.Next = nil
	return slow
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
