package linkedlist

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Xlussov/Linked_list/node"
)

func CheckIntegrity(expect []int,ll *LinkedList[int]) error {
	current := ll.head
	for i, v := range expect {
		if current == nil {
			return fmt.Errorf("list ended to early at index %d", i)
		}

		if current.Value != v {
			return fmt.Errorf("at index: %d expected: %d, but got: %d", i, v, current.Value)
		}

		current = current.Next
	}

	if current != nil {
		return errors.New("list has extra elements")
	}

	return nil
}

func CheckHeadNode(expect int, ll *LinkedList[int]) error {
	if ll.head.Value != expect {
		return fmt.Errorf("expected head value %d, but got: %d",expect, ll.head.Value)
	}
	return nil
} 

func CheckTailNode(expect int, ll *LinkedList[int]) error {
	if ll.tail.Value != expect {
		return fmt.Errorf("expected tail value %d, but got: %d",expect, ll.tail.Value)
	}
	return nil
} 

func CheckValue(expect int, current int) error {
	if expect != current {
		return fmt.Errorf("expected value %d, but got: %d",expect, current)
	}
	return nil
}


func TestLinkedListAddFirst(t *testing.T){
	ll := New[int]()
	ll.AddFirst(10)
	ll.AddFirst(20)
	ll.AddFirst(30)
	ll.AddFirst(40)
	ll.AddFirst(50)

	expectHeadValue := 50
 	expectTailValue := 10
	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	expect := []int{50, 40, 30, 20, 10}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}
}

func TestLinkedListAddLast(t *testing.T){
	ll := New[int]()
	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)
	ll.AddLast(40)
	ll.AddLast(50)

	expectHeadValue := 10
 	expectTailValue := 50

	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	expect := []int{10, 20, 30, 40, 50}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}
}

func TestLinkedListAddAfterNode(t *testing.T){
	ll := New[int]()

	if err := ll.AddAfterNode(10, ll.head); err == nil {
		t.Errorf("adding to the nil list")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	if err := ll.AddAfterNode(10, nil); err == nil {
		t.Errorf("adding element to list after nil pointer")
	}

	ll.AddAfterNode(25, ll.head.Next)

	expectHeadValue := 10
	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

 	expectTailValue := 30
	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	expect := []int{10, 20, 25, 30}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}

	expectValueAfterHead := 15
	ll.AddAfterNode(expectValueAfterHead, ll.head)
	if err := CheckValue(expectValueAfterHead, ll.head.Next.Value); err != nil {
		t.Error(err)
	}

	expectNewTailValue := 35
	ll.AddAfterNode(expectNewTailValue, ll.tail)
	if err := CheckTailNode(expectNewTailValue, ll); err != nil {
		t.Error(err)
	}
}

func TestLinkedListRemoveFirst(t *testing.T) {
	ll := New[int]()

	if _, err := ll.RemoveFirst(); err == nil {
		t.Errorf("expected error when removing from empty list")
	}

	ll.AddLast(10)
	val, err := ll.RemoveFirst()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 10 {
		t.Errorf("expected 10, got %d", val)
	}
	if !ll.isEmpty() {
		t.Errorf("list should be empty after removing single element")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	val, _ = ll.RemoveFirst()
	if val != 10 {
		t.Errorf("expected 10, got %d", val)
	}

	expectHeadValue := 20
	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

	expect := []int{20, 30}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}
}

func TestLinkedListRemoveLast(t *testing.T) {
	ll := New[int]()

	if _, err := ll.RemoveLast(); err == nil {
		t.Errorf("expected error when removing from empty list")
	}

	ll.AddLast(10)
	val, err := ll.RemoveLast()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if val != 10 {
		t.Errorf("expected 10, got %d", val)
	}
	if !ll.isEmpty() {
		t.Errorf("list should be empty after removing single element")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	val, _ = ll.RemoveLast()
	if val != 30 {
		t.Errorf("expected 30, got %d", val)
	}

	expectTailValue := 20
	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	expect := []int{10, 20}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}
}

func TestLinkedListRemove(t *testing.T) {
	ll := New[int]()

	if err := ll.Remove(10); err == nil {
		t.Errorf("expected error when removing from empty list")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	if err := ll.Remove(10); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expectHeadValue := 20
	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

	if err := ll.Remove(30); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expectTailValue := 20
	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	ll.AddLast(30)
	ll.AddLast(40)
	if err := ll.Remove(30); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expect := []int{20, 40}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}

	if err := ll.Remove(999); err == nil {
		t.Errorf("expected error when removing non-existent value")
	}
}

func TestLinkedListRemoveAtNode(t *testing.T) {
	ll := New[int]()

	if err := ll.RemoveAtNode(nil); err == nil {
		t.Errorf("expected error when removing from empty list")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	if err := ll.RemoveAtNode(ll.head); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expectHeadValue := 20
	if err := CheckHeadNode(expectHeadValue, ll); err != nil {
		t.Error(err)
	}

	if err := ll.RemoveAtNode(ll.tail); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expectTailValue := 20
	if err := CheckTailNode(expectTailValue, ll); err != nil {
		t.Error(err)
	}

	ll.AddLast(30)
	ll.AddLast(40)
	if err := ll.RemoveAtNode(ll.head.Next); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expect := []int{20, 40}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}

	other := &node.Node[int]{Value: 999}
	if err := ll.RemoveAtNode(other); err == nil {
		t.Errorf("expected error when removing node not in list")
	}
}

func TestLinkedListFindNode(t *testing.T) {
	ll := New[int]()

	if _, err := ll.FindNode(10); err == nil {
		t.Errorf("finding in empty list should return error")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	node, err := ll.FindNode(20)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if node.Value != 20 {
		t.Errorf("expected node with value 20, got %d", node.Value)
	}

	if _, err := ll.FindNode(40); err == nil {
		t.Errorf("finding non-existing value should return error")
	}
}

func TestLinkedListFindAllNodes(t *testing.T) {
	ll := New[int]()

	if _, err := ll.FindAllNodes(10); err == nil {
		t.Errorf("finding in empty list should return error")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(10)
	ll.AddLast(30)
	ll.AddLast(10)

	nodes, err := ll.FindAllNodes(10)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(nodes) != 3 {
		t.Errorf("expected 3 nodes with value 10, got %d", len(nodes))
	}

	nodes, err = ll.FindAllNodes(40)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if len(nodes) != 0 {
		t.Errorf("expected 0 nodes with value 40, got %d", len(nodes))
	}
}

func TestLinkedListGetFirst(t *testing.T) {
	ll := New[int]()

	if _, err := ll.GetFirst(); err == nil {
		t.Errorf("getting first element from empty list should return error")
	}

	ll.AddLast(10)
	ll.AddLast(20)

	expectFirst := 10
	if value, err := ll.GetFirst(); err != nil {
		t.Errorf("unexpected error: %v", err)
	} else if value != expectFirst {
		t.Errorf("expected first value %d, got %d", expectFirst, value)
	}
}

func TestLinkedListGetLast(t *testing.T) {
	ll := New[int]()

	if _, err := ll.GetLast(); err == nil {
		t.Errorf("getting last element from empty list should return error")
	}

	ll.AddLast(10)
	ll.AddLast(20)

	expectLast := 20
	if value, err := ll.GetLast(); err != nil {
		t.Errorf("unexpected error: %v", err)
	} else if value != expectLast {
		t.Errorf("expected last value %d, got %d", expectLast, value)
	}
}

func TestLinkedListForEachNode(t *testing.T) {
	ll := New[int]()

	called := false
	ll.ForEachNode(func(node *node.Node[int]) {
		called = true
	})
	if called {
		t.Errorf("expected ForEachNode not to be called on empty list")
	}

	ll.AddLast(10)
	ll.AddLast(20)
	ll.AddLast(30)

	values := []int{}
	ll.ForEachNode(func(node *node.Node[int]) {
		values = append(values, node.Value)
	})

	expect := []int{10, 20, 30}
	if err := CheckIntegrity(expect, ll); err != nil {
		t.Error(err)
	}
	for i, v := range values {
		if v != expect[i] {
			t.Errorf("expected value %d at index %d, got %d", expect[i], i, v)
		}
	}
}

func TestLinkedListConcat(t *testing.T) {
	ll1 := New[int]()
	ll2 := New[int]()

	ll1.Concat(ll2)
	if !ll1.isEmpty() {
		t.Errorf("expected ll1 to remain empty after concat with empty ll2")
	}

	ll2.AddLast(10)
	ll2.AddLast(20)
	ll1.Concat(ll2)

	expect := []int{10, 20}
	if err := CheckIntegrity(expect, ll1); err != nil {
		t.Error(err)
	}
	if ll1.head != ll2.head || ll1.tail != ll2.tail {
		t.Errorf("expected ll1 to share head/tail with ll2 after concat")
	}

	ll3 := New[int]()
	ll3.AddLast(30)
	ll3.AddLast(40)

	ll1.Concat(ll3)
	expect = []int{10, 20, 30, 40}
	if err := CheckIntegrity(expect, ll1); err != nil {
		t.Error(err)
	}

	expectTail := 40
	if err := CheckTailNode(expectTail, ll1); err != nil {
		t.Error(err)
	}
}
