package structures

import (
	"fmt"
	"testing"
)

// ========== ARRAY ==========

func BenchmarkArrayPush(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := NewArray[int]()
		a.Init(1000)
		for j := 0; j < 1000; j++ {
			a.Push(j)
		}
	}
}

func BenchmarkArrayPushIdx(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := NewArray[int]()
		a.Init(1000)
		for j := 0; j < 100; j++ {
			a.Push(j)
		}
		for j := 0; j < 100; j++ {
			a.PushIdx(0, j)
		}
	}
}

func BenchmarkArrayDel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := NewArray[int]()
		a.Init(1000)
		for j := 0; j < 1000; j++ {
			a.Push(j)
		}
		for j := 0; j < 1000; j++ {
			a.DelInd(0)
		}
	}
}

func BenchmarkArrayGet(b *testing.B) {
	for i := 0; i < b.N; i++ {
		a := NewArray[int]()
		a.Init(1000)
		for j := 0; j < 1000; j++ {
			a.Push(j)
		}
		for j := 0; j < 1000; j++ {
			a.Get(j)
		}
	}
}

// ========== FORWARD LIST ==========

func BenchmarkForwardListPush(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := NewForwardList[int]()
		for j := 0; j < 1000; j++ {
			f.Push(j)
		}
	}
}

func BenchmarkForwardListPushHead(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := NewForwardList[int]()
		for j := 0; j < 1000; j++ {
			f.PushHead(j)
		}
	}
}

func BenchmarkForwardListDel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := NewForwardList[int]()
		for j := 0; j < 1000; j++ {
			f.Push(j)
		}
		for j := 0; j < 1000; j++ {
			f.Del(j)
		}
	}
}

func BenchmarkForwardListGet(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := NewForwardList[int]()
		for j := 0; j < 1000; j++ {
			f.Push(j)
		}
		for j := 0; j < 1000; j++ {
			f.Get(j)
		}
	}
}

// ========== DOUBLY LIST ==========

func BenchmarkDoublyListPush(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := NewDoublyList[int]()
		for j := 0; j < 1000; j++ {
			l.Push(j)
		}
	}
}

func BenchmarkDoublyListPushHead(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := NewDoublyList[int]()
		for j := 0; j < 1000; j++ {
			l.PushHead(j)
		}
	}
}

func BenchmarkDoublyListDel(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := NewDoublyList[int]()
		for j := 0; j < 1000; j++ {
			l.Push(j)
		}
		for j := 0; j < 1000; j++ {
			l.Del(j)
		}
	}
}

func BenchmarkDoublyListGet(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l := NewDoublyList[int]()
		for j := 0; j < 1000; j++ {
			l.Push(j)
		}
		for j := 0; j < 1000; j++ {
			l.Get(j)
		}
	}
}

// ========== STACK ==========

func BenchmarkStackPush(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := NewStack[int]()
		s.Init(1000)
		for j := 0; j < 1000; j++ {
			s.Push(j)
		}
	}
}

func BenchmarkStackPop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := NewStack[int]()
		s.Init(1000)
		for j := 0; j < 1000; j++ {
			s.Push(j)
		}
		for j := 0; j < 1000; j++ {
			s.Pop()
		}
	}
}

func BenchmarkStackPeek(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := NewStack[int]()
		s.Init(1000)
		for j := 0; j < 1000; j++ {
			s.Push(j)
		}
		for j := 0; j < 1000; j++ {
			s.Peek()
		}
	}
}

// ========== QUEUE ==========

func BenchmarkQueuePush(b *testing.B) {
	for i := 0; i < b.N; i++ {
		q := NewQueue[int]()
		q.Init(1000)
		for j := 0; j < 1000; j++ {
			q.Push(j)
		}
	}
}

func BenchmarkQueuePop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		q := NewQueue[int]()
		q.Init(1000)
		for j := 0; j < 1000; j++ {
			q.Push(j)
		}
		for j := 0; j < 1000; j++ {
			q.Pop()
		}
	}
}

func BenchmarkQueuePeek(b *testing.B) {
	for i := 0; i < b.N; i++ {
		q := NewQueue[int]()
		q.Init(1000)
		for j := 0; j < 1000; j++ {
			q.Push(j)
		}
		for j := 0; j < 1000; j++ {
			q.Peek()
		}
	}
}

// ========== HASH TABLE ==========

func BenchmarkHashTableInsert(b *testing.B) {
	for i := 0; i < b.N; i++ {
		h := NewHashTable()
		h.Init(1000)
		for j := 0; j < 1000; j++ {
			h.Add(fmt.Sprintf("%d", j))
		}
	}
}

func BenchmarkHashTableContains(b *testing.B) {
	for i := 0; i < b.N; i++ {
		h := NewHashTable()
		h.Init(1000)
		for j := 0; j < 1000; j++ {
			h.Add(fmt.Sprintf("%d", j))
		}
		for j := 0; j < 1000; j++ {
			h.Contains(fmt.Sprintf("%d", j))
		}
	}
}

func BenchmarkHashTableRemove(b *testing.B) {
	for i := 0; i < b.N; i++ {
		h := NewHashTable()
		h.Init(1000)
		for j := 0; j < 1000; j++ {
			h.Add(fmt.Sprintf("%d", j))
		}
		for j := 0; j < 1000; j++ {
			h.Remove(fmt.Sprintf("%d", j))
		}
	}
}

// ========== COMPLETE BINARY TREE ==========

func BenchmarkTreeInsert(b *testing.B) {
	for i := 0; i < b.N; i++ {
		t := NewCompleteBinaryTree[int]()
		for j := 0; j < 1000; j++ {
			t.Insert(j)
		}
	}
}

func BenchmarkTreeSearch(b *testing.B) {
	for i := 0; i < b.N; i++ {
		t := NewCompleteBinaryTree[int]()
		for j := 0; j < 1000; j++ {
			t.Insert(j)
		}
		for j := 0; j < 1000; j++ {
			t.Search(j)
		}
	}
}

func BenchmarkTreeIsComplete(b *testing.B) {
	for i := 0; i < b.N; i++ {
		t := NewCompleteBinaryTree[int]()
		for j := 0; j < 1000; j++ {
			t.Insert(j)
		}
		for j := 0; j < 100; j++ {
			t.IsComplete()
		}
	}
}
