package linkedlist

import (
	"errors"
	"fmt"

	"github.com/Xlussov/Linked_list/node"
)

var (
  ErrEmptyList      = errors.New("impossible operation on empty list")
  ErrValueNotFound  = errors.New("value not found in the list")
  ErrNodeNotFound  = errors.New("node not found in the list")
  ErrInvalidIndex   = errors.New("invalid index")
	ErrNilPointer = errors.New("can't use nil as a pointer")
)


type LinkedList[T comparable] struct {
	head  *node.Node[T]
	tail  *node.Node[T]
}

func New[T comparable]() *LinkedList[T] {
	return &LinkedList[T]{
		head: nil,
		tail: nil,
	}
}

//TODO realize sort method and merge algorihm
//TODO write tests

//* Insert methods
func (ll *LinkedList[T]) AddFirst(value T) {
	nn := node.New(value, nil)
	if ll.isEmpty() {
		ll.initialize(nn)
	} else {
		nn.Next = ll.head
		ll.head = nn
	}
}
 
func (ll *LinkedList[T]) AddLast(value T) {
	nn := node.New(value, nil)
	if ll.isEmpty() {
		ll.initialize(nn)
	} else {
		ll.tail.Next = nn
		ll.tail = nn
	}
}

func (ll *LinkedList[T]) AddAfterNode(value T, sn *node.Node[T]) error {
	if ll.isEmpty(){
		return ErrEmptyList
	}

	if sn == nil {
		return ErrNilPointer
	}

	if ll.tail == sn {
		ll.AddLast(value)
		return nil
	}
	nn := node.New(value, nil)

	current := ll.head
	for current.Next != nil {
		if current == sn {
			nn.Next = current.Next
			current.Next = nn
			return nil
		}
		current = current.Next
	}

	return ErrNodeNotFound
}


//* Remove methods
func (ll *LinkedList[T]) RemoveFirst() (T, error) {
	if ll.isEmpty() {
		var zero T
		return zero, ErrEmptyList
	}
	rv := ll.head.Value

	if ll.hasOneNode() {
		ll.reset()
	} else {
		next := ll.head.Next
		ll.head.Next = nil 
		ll.head	= next
	}

	return rv, nil
}

func (ll *LinkedList[T]) RemoveLast() (T, error) {
	if ll.isEmpty() {
		var zero T
		return zero, ErrEmptyList
	}
	rv := ll.tail.Value

	if ll.hasOneNode() {
		ll.reset()
	} else {
		prev := ll.getNodeBeforeLast()
		prev.Next = nil
		ll.tail = prev
	}

	return rv, nil
}

func (ll *LinkedList[T]) Remove(value T) error {
	if ll.isEmpty(){
		return ErrEmptyList
	}

	if ll.head.Value == value {
		ll.RemoveFirst()
		return nil
	}

	if ll.tail.Value == value {
		ll.RemoveLast()
		return nil
	}

	current := ll.head
	prev := ll.head
	for current.Next != nil {
		if current.Value == value {
			prev.Next = current.Next
			current.Next = nil
			return nil
		}
		prev = current
		current = current.Next
	}

	return ErrValueNotFound
}

func (ll *LinkedList[T]) RemoveAtNode(node *node.Node[T]) error {
	if ll.isEmpty(){
		return ErrEmptyList
	}

	if ll.head == node {
		ll.RemoveFirst()
		return nil
	}

	if ll.tail == node {
		ll.RemoveLast()
		return nil
	}

	current := ll.head
	prev := ll.head
	for current.Next != nil {
		if current == node {
			prev.Next = current.Next
			current.Next = nil
			return nil
		}
		prev = current
		current = current.Next
	}

	return ErrNodeNotFound
}


//* Find methods
func (ll *LinkedList[T]) FindNode(value T) (*node.Node[T], error) {
	if ll.isEmpty(){
		return nil, ErrEmptyList
	}

	current := ll.head
	for current != nil {
		if current.Value == value {
			return current, nil
		}
		current = current.Next
	}

	return nil, ErrValueNotFound
}

func (ll *LinkedList[T]) FindAllNodes(value T) ([]*node.Node[T], error) {
	if ll.isEmpty(){
		return nil, ErrEmptyList
	}

	result := []*node.Node[T]{}
	current := ll.head
	for current != nil {
		if current.Value == value {
			result = append(result, current)
		}
		current = current.Next
	}
	return result, nil
}


//* Access methods
func (ll *LinkedList[T]) GetFirst() (T, error){
	var zero T
	if ll.isEmpty(){
		return zero, ErrEmptyList
	}

	return ll.head.Value, nil
}

func (ll *LinkedList[T]) GetLast() (T, error){
	var zero T
	if ll.isEmpty(){
		return zero, ErrEmptyList
	}

	return ll.tail.Value, nil
}


//? Utility methods
func (ll *LinkedList[T]) ForEachNode(f func(node *node.Node[T])) {
  current := ll.head
  for current != nil {
    f(current)
    current = current.Next
  }
}

func (ll *LinkedList[T]) Concat(other *LinkedList[T]) {
	if other.isEmpty() {
		return
	}

	if ll.isEmpty() {
		ll.head = other.head
		ll.tail = other.tail
	} else {
		ll.tail.Next = other.head
		ll.tail = other.tail
	}	
}

func (ll *LinkedList[T]) isEmpty() bool {
	return ll.head == nil
}

func (ll *LinkedList[T]) initialize(nn *node.Node[T]) {
	ll.head = nn
	ll.tail = nn
}

func (ll *LinkedList[T]) hasOneNode() bool {
	return ll.head == ll.tail
}

func (ll *LinkedList[T]) reset() {
	ll.head = nil
	ll.tail = nil
}

func (ll *LinkedList[T]) getNodeBeforeLast() *node.Node[T] {
	if ll.isEmpty() && ll.hasOneNode() {
		return nil
	}

	current := ll.head
	for current.Next != ll.tail {
		current = current.Next
	}

	return current
}


//! DEBUG METHODS
func (l *LinkedList[T]) Print() {
  for cur := l.head; cur != nil; cur = cur.Next {
    fmt.Printf("%v -> ", cur.Value)
  }
  fmt.Println("nil")
}