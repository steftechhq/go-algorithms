package main

import (
	"container/list"
	"fmt"
)

func main() {
	l := list.New()
	l.PushBack(1)

	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(12)
	fmt.Println("Size is ", l.Len())
	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Println(e.Value)
	}

}
