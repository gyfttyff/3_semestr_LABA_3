package structures

import (
	"encoding/gob"
	"fmt"
	"os"
)

type Node[T comparable] struct {
	data T
	next *Node[T]
}

type ForwardList[T comparable] struct {
	head *Node[T]
}

func NewForwardList[T comparable]() *ForwardList[T] {
	return &ForwardList[T]{}
}

func (f *ForwardList[T]) PushHead(value T) {
	node := &Node[T]{data: value, next: f.head}
	f.head = node
}

func (f *ForwardList[T]) Push(value T) {
	if f.head == nil {
		f.PushHead(value)
		return
	}
	curr := f.head
	for curr.next != nil {
		curr = curr.next
	}
	curr.next = &Node[T]{data: value}
}

func (f *ForwardList[T]) Del(value T) {
	if f.head == nil {
		return
	}
	if f.head.data == value {
		f.head = f.head.next
		return
	}
	curr := f.head
	for curr.next != nil {
		if curr.next.data == value {
			curr.next = curr.next.next
			return
		}
		curr = curr.next
	}
}

func (f *ForwardList[T]) Get(value T) T {
	curr := f.head
	for curr != nil {
		if curr.data == value {
			return curr.data
		}
		curr = curr.next
	}
	panic("Value not found")
}

func (f *ForwardList[T]) Print() {
	fmt.Print("List: ")
	curr := f.head
	for curr != nil {
		fmt.Print(curr.data)
		if curr.next != nil {
			fmt.Print(" -> ")
		}
		curr = curr.next
	}
	fmt.Println(" -> nullptr")
}

func (f *ForwardList[T]) SaveText(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	curr := f.head
	for curr != nil {
		fmt.Fprintln(file, curr.data)
		curr = curr.next
	}
	return nil
}

func (f *ForwardList[T]) LoadText(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		return false
	}
	defer file.Close()
	f.head = nil
	var val T
	for {
		if _, err := fmt.Fscan(file, &val); err != nil {
			break
		}
		f.Push(val)
	}
	return true
}

func (f *ForwardList[T]) PushBefore(target T, value T) {
	if f.head == nil {
		return
	}
	if f.head.data == target {
		f.PushHead(value)
		return
	}
	curr := f.head
	for curr.next != nil && curr.next.data != target {
		curr = curr.next
	}
	if curr.next != nil {
		newNode := &Node[T]{data: value, next: curr.next}
		curr.next = newNode
	}
}

func (f *ForwardList[T]) PushAfter(target T, value T) {
	curr := f.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil {
		newNode := &Node[T]{data: value, next: curr.next}
		curr.next = newNode
	}
}

func (f *ForwardList[T]) DelHead() {
	if f.head == nil {
		return
	}
	f.head = f.head.next
}

func (f *ForwardList[T]) DelTail() {
	if f.head == nil {
		return
	}
	if f.head.next == nil {
		f.head = nil
		return
	}
	curr := f.head
	for curr.next.next != nil {
		curr = curr.next
	}
	curr.next = nil
}

func (f *ForwardList[T]) DelBefore(target T) {
	if f.head == nil || f.head.data == target {
		return
	}
	if f.head.next != nil && f.head.next.data == target {
		f.DelHead()
		return
	}
	curr := f.head
	for curr.next != nil && curr.next.next != nil && curr.next.next.data != target {
		curr = curr.next
	}
	if curr.next != nil && curr.next.next != nil {
		curr.next = curr.next.next
	}
}

func (f *ForwardList[T]) DelAfter(target T) {
	curr := f.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil && curr.next != nil {
		curr.next = curr.next.next
	}
}

func (f *ForwardList[T]) GetIdx(index int) T {
	curr := f.head
	i := 0
	for curr != nil {
		if i == index {
			return curr.data
		}
		curr = curr.next
		i++
	}
	panic("Index out of bounds")
}

func (f *ForwardList[T]) GetHead() T {
	if f.head == nil {
		panic("List is empty")
	}
	return f.head.data
}

func (f *ForwardList[T]) GetTail() T {
	if f.head == nil {
		panic("List is empty")
	}
	curr := f.head
	for curr.next != nil {
		curr = curr.next
	}
	return curr.data
}

func (f *ForwardList[T]) Clear() {
	f.head = nil
}

func (f *ForwardList[T]) SaveBin(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var data []T
	curr := f.head
	for curr != nil {
		data = append(data, curr.data)
		curr = curr.next
	}

	enc := gob.NewEncoder(file)
	return enc.Encode(data)
}

func (f *ForwardList[T]) LoadBin(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		return false
	}
	defer file.Close()

	var data []T
	dec := gob.NewDecoder(file)
	if err := dec.Decode(&data); err != nil {
		return false
	}

	f.head = nil
	for _, v := range data {
		f.Push(v)
	}
	return true
}
