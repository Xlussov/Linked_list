package main

import (
	"fmt"
	"sort"

	linkedlist "github.com/Xlussov/Linked_list/linked_list"
	"github.com/Xlussov/Linked_list/node"
)



func main() {
	ll1 := linkedlist.New[int]()
	ll1.AddLast(1)
	ll1.AddLast(5)
	ll1.AddLast(7)
	ll1.AddLast(10)
	ll1.AddLast(3)

	ll2 := linkedlist.New[int]()
	ll2.AddLast(2)
	ll2.AddLast(6)
	ll2.AddLast(8)
	ll2.AddLast(11)
	ll2.AddLast(0)


	list1 := []int{}
	ll1.ForEachNode(func(node *node.Node[int]) {
		list1 = append(list1, node.Value)
	})
	sort.Slice(list1, func(i, j int) bool {
		return list1[i] < list1[j]
	})
	

	list2 := []int{}
	ll2.ForEachNode(func(node *node.Node[int]) {
		list2 = append(list2, node.Value)
	})
	sort.Slice(list2, func(i, j int) bool {
		return list1[i] < list1[j]
	})

	sortedList := append(list1, list2...)

	sort.Slice(sortedList, func(i, j int) bool {
		return sortedList[i] < sortedList[j]
	})
		
	fmt.Println(sortedList)
}