package main

import (
	"fmt"

	linkedlist "github.com/Xlussov/Linked_list/linked_list"
	"github.com/Xlussov/Linked_list/node"
)



func main() {
	ll := linkedlist.New[int]()

	ll.AddFirst(10)
	ll.AddFirst(20)
	ll.AddFirst(30)
	ll.AddFirst(20)
	ll.AddFirst(40)
	ll.AddFirst(30)

	
	// ll.AddLast(10)
	// ll.AddLast(20)
	// ll.AddLast(30)


	// _, _ = ll.RemoveFirst()
	// _, _ = ll.RemoveFirst()
	// _, _ = ll.RemoveFirst()

	// val, err := ll.RemoveFirst()
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// fmt.Println(val)

	// _, _ = ll.RemoveLast()
	// _, _ = ll.RemoveLast()
	// _, _ = ll.RemoveLast()

	// node, _ := ll.FindNode(20)
	// ll.Print()


	// if err := ll.AddAfterNode(44, node); err != nil {
	// 	fmt.Println(err)
	// }

	// fmt.Println(node)

	// nodes := ll.FindAll(10)
	// fmt.Println(nodes)

	// err := ll.RemoveAt(node)
	// if err != nil {
	// 	fmt.Println(err)
	// }




	// err = ll.Remove(20)
	// if err != nil {
	// 	fmt.Println(err)
	// }

	ll.ForEachNode(func(node *node.Node[int]) {
		fmt.Println(node.Value)
	})
	fmt.Println(ll)



	ll1 := linkedlist.New[int]()

	ll1.AddFirst(10)
	ll1.AddFirst(20)
	ll1.AddFirst(30)
	ll1.Print()	
		
	ll2 := linkedlist.New[int]()

	ll2.AddFirst(40)
	ll2.AddFirst(50)
	ll2.AddFirst(60)

	ll1.Concat(ll2)
	ll1.Print()	


	// ll.Print()	
}