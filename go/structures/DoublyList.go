package structures

import (
	"encoding/gob"
	"fmt"
	"os"
)

type DNode[T comparable] struct {
	data T
	prev *DNode[T]
	next *DNode[T]
}

type DoublyList[T comparable] struct {
	head *DNode[T]
	tail *DNode[T]
}

func NewDoublyList[T comparable]() *DoublyList[T] {
	return &DoublyList[T]{}
}

func (d *DoublyList[T]) Push(value T) {
	node := &DNode[T]{data: value}
	if d.tail == nil {
		d.head = node
		d.tail = node
	} else {
		node.prev = d.tail
		d.tail.next = node
		d.tail = node
	}
}

func (d *DoublyList[T]) PushHead(value T) {
	node := &DNode[T]{data: value, next: d.head}
	if d.head != nil {
		d.head.prev = node
	} else {
		d.tail = node
	}
	d.head = node
}

func (d *DoublyList[T]) Del(value T) {
	curr := d.head
	for curr != nil {
		if curr.data == value {
			if curr.prev != nil {
				curr.prev.next = curr.next
			} else {
				d.head = curr.next
			}
			if curr.next != nil {
				curr.next.prev = curr.prev
			} else {
				d.tail = curr.prev
			}
			return
		}
		curr = curr.next
	}
}

func (d *DoublyList[T]) Get(value T) T {
	curr := d.head
	for curr != nil {
		if curr.data == value {
			return curr.data
		}
		curr = curr.next
	}
	panic("Value not found")
}

func (d *DoublyList[T]) Print() {
	fmt.Print("DList: ")
	curr := d.head
	for curr != nil {
		fmt.Print(curr.data)
		if curr.next != nil {
			fmt.Print(" <-> ")
		}
		curr = curr.next
	}
	fmt.Println(" <-> nullptr")
}

func (d *DoublyList[T]) SaveText(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()
	curr := d.head
	for curr != nil {
		fmt.Fprintln(file, curr.data)
		curr = curr.next
	}
	return nil
}

func (d *DoublyList[T]) LoadText(filename string) bool {
	file, err := os.Open(filename)
	if err != nil {
		return false
	}
	defer file.Close()
	d.head = nil
	d.tail = nil
	var val T
	for {
		if _, err := fmt.Fscan(file, &val); err != nil {
			break
		}
		d.Push(val)
	}
	return true
}

func (d *DoublyList[T]) PushBefore(target T, value T) {
	curr := d.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil {
		newNode := &DNode[T]{data: value, prev: curr.prev, next: curr}
		if curr.prev != nil {
			curr.prev.next = newNode
		} else {
			d.head = newNode
		}
		curr.prev = newNode
	}
}

func (d *DoublyList[T]) PushAfter(target T, value T) {
	curr := d.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil {
		newNode := &DNode[T]{data: value, prev: curr, next: curr.next}
		if curr.next != nil {
			curr.next.prev = newNode
		} else {
			d.tail = newNode
		}
		curr.next = newNode
	}
}

func (d *DoublyList[T]) DelHead() {
	if d.head == nil {
		return
	}
	d.head = d.head.next
	if d.head != nil {
		d.head.prev = nil
	} else {
		d.tail = nil
	}
}

func (d *DoublyList[T]) DelTail() {
	if d.tail == nil {
		return
	}
	d.tail = d.tail.prev
	if d.tail != nil {
		d.tail.next = nil
	} else {
		d.head = nil
	}
}

func (d *DoublyList[T]) DelBefore(target T) {
	curr := d.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil && curr.prev != nil {
		toDelete := curr.prev
		if toDelete.prev != nil {
			toDelete.prev.next = curr
			curr.prev = toDelete.prev
		} else {
			d.head = curr
			curr.prev = nil
		}
	}
}

func (d *DoublyList[T]) DelAfter(target T) {
	curr := d.head
	for curr != nil && curr.data != target {
		curr = curr.next
	}
	if curr != nil && curr.next != nil {
		toDelete := curr.next
		if toDelete.next != nil {
			toDelete.next.prev = curr
			curr.next = toDelete.next
		} else {
			d.tail = curr
			curr.next = nil
		}
	}
}

func (d *DoublyList[T]) GetIdx(index int) T {
	curr := d.head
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

func (d *DoublyList[T]) GetHead() T {
	if d.head == nil {
		panic("List is empty")
	}
	return d.head.data
}

func (d *DoublyList[T]) GetTail() T {
	if d.tail == nil {
		panic("List is empty")
	}
	return d.tail.data
}

func (d *DoublyList[T]) Clear() {
	d.head = nil
	d.tail = nil
}

func (d *DoublyList[T]) SaveBin(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var data []T
	curr := d.head
	for curr != nil {
		data = append(data, curr.data)
		curr = curr.next
	}

	enc := gob.NewEncoder(file)
	return enc.Encode(data)
}

func (d *DoublyList[T]) LoadBin(filename string) bool {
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

	d.head = nil
	d.tail = nil
	for _, v := range data {
		d.Push(v)
	}
	return true
}
