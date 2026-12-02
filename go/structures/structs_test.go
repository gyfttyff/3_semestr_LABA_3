package structures

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ========== ARRAY ==========

func TestArrayInit(t *testing.T) {
	a := NewArray[int]()
	a.Init(5)
	assert.Equal(t, 0, a.Len())
}

func TestArrayPushGetLen(t *testing.T) {
	a := NewArray[int]()
	a.Init(2)
	a.Push(10)
	a.Push(30)
	a.PushIdx(1, 20)
	assert.Equal(t, 3, a.Len())
	assert.Equal(t, 20, a.Get(1))
	assert.Equal(t, 10, a.Get(0))
	assert.Equal(t, 30, a.Get(2))
}

func TestArrayPushIdxErrors(t *testing.T) {
	a := NewArray[int]()
	a.Push(1)
	assert.Panics(t, func() { a.PushIdx(-1, 0) })
	assert.Panics(t, func() { a.PushIdx(5, 0) })
	assert.NotPanics(t, func() { a.PushIdx(0, 9) })
	assert.NotPanics(t, func() { a.PushIdx(a.Len(), 8) })
}

func TestArrayGetDelErrors(t *testing.T) {
	a := NewArray[int]()
	assert.Panics(t, func() { a.Get(0) })
	assert.Panics(t, func() { a.DelInd(0) })
}

func TestArrayDelAndClear(t *testing.T) {
	a := NewArray[int]()
	a.Push(1)
	a.Push(2)
	a.Push(3)
	a.DelInd(0)
	assert.Equal(t, 2, a.Get(0))
	assert.Equal(t, 2, a.Len())
	a.Clear()
	assert.Equal(t, 0, a.Len())
	a.Push(5)
	assert.Equal(t, 1, a.Len())
}

func TestArrayResize(t *testing.T) {
	a := NewArray[int]()
	a.Init(2)
	for i := 0; i < 10; i++ {
		a.Push(i)
	}
	assert.Equal(t, 10, a.Len())
	for i := 0; i < 10; i++ {
		assert.Equal(t, i, a.Get(i))
	}
}

func TestArraySerializeText(t *testing.T) {
	a := NewArray[int]()
	a.Push(1)
	a.Push(2)
	a.Push(3)
	require.NoError(t, a.SaveText("go_a.txt"))
	b := NewArray[int]()
	require.True(t, b.LoadText("go_a.txt"))
	assert.Equal(t, 3, b.Len())
	assert.Equal(t, 3, b.Get(2))
	os.Remove("go_a.txt")
}

func TestArraySerializeBin(t *testing.T) {
	a := NewArray[int]()
	a.Push(7)
	a.Push(8)
	require.NoError(t, a.SaveBin("go_a.bin"))
	b := NewArray[int]()
	require.True(t, b.LoadBin("go_a.bin"))
	assert.Equal(t, 2, b.Len())
	assert.Equal(t, 8, b.Get(1))
	os.Remove("go_a.bin")
}

func TestArrayLoadBadFile(t *testing.T) {
	a := NewArray[int]()
	assert.False(t, a.LoadText("nonexistent_xyz.txt"))
	assert.False(t, a.LoadBin("nonexistent_xyz.bin"))
}

// ========== FORWARD LIST ==========

func TestForwardListPushHead(t *testing.T) {
	f := NewForwardList[int]()
	f.PushHead(2)
	f.PushHead(1)
	f.Push(3)
	assert.Equal(t, 1, f.GetHead())
	assert.Equal(t, 3, f.GetTail())
}

func TestForwardListPush(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	assert.Equal(t, 1, f.Get(1))
	assert.Equal(t, 2, f.Get(2))
	assert.Equal(t, 3, f.Get(3))
}

func TestForwardListPushBefore(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(3)
	f.PushBefore(3, 2)
	assert.Equal(t, 2, f.GetIdx(1))
	assert.Equal(t, 3, f.GetIdx(2))
}

func TestForwardListPushAfter(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(3)
	f.PushAfter(1, 2)
	assert.Equal(t, 2, f.GetIdx(1))
	assert.Equal(t, 3, f.GetIdx(2))
}

func TestForwardListDel(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	f.Del(2)
	assert.Panics(t, func() { f.Get(2) })
	assert.Equal(t, 1, f.Get(1))
	assert.Equal(t, 3, f.Get(3))
}

func TestForwardListDelHead(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	f.DelHead()
	assert.Equal(t, 2, f.GetHead())
}

func TestForwardListDelTail(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	f.DelTail()
	assert.Equal(t, 2, f.GetTail())
}

func TestForwardListDelBefore(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	f.DelBefore(3)
	assert.Equal(t, 1, f.GetIdx(0))
	assert.Equal(t, 3, f.GetIdx(1))
}

func TestForwardListDelAfter(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Push(3)
	f.DelAfter(1)
	assert.Equal(t, 1, f.GetIdx(0))
	assert.Equal(t, 3, f.GetIdx(1))
}

func TestForwardListDelEmpty(t *testing.T) {
	f := NewForwardList[int]()
	assert.NotPanics(t, func() { f.Del(99) })
	assert.NotPanics(t, func() { f.DelHead() })
	assert.NotPanics(t, func() { f.DelTail() })
}

func TestForwardListGetNotFound(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	assert.Panics(t, func() { f.Get(99) })
}

func TestForwardListGetIdx(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(10)
	f.Push(20)
	f.Push(30)
	assert.Equal(t, 10, f.GetIdx(0))
	assert.Equal(t, 20, f.GetIdx(1))
	assert.Equal(t, 30, f.GetIdx(2))
	assert.Panics(t, func() { f.GetIdx(5) })
}

func TestForwardListGetHead(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	assert.Equal(t, 1, f.GetHead())
	assert.Panics(t, func() { NewForwardList[int]().GetHead() })
}

func TestForwardListGetTail(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	assert.Equal(t, 2, f.GetTail())
	assert.Panics(t, func() { NewForwardList[int]().GetTail() })
}

func TestForwardListClear(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	f.Clear()
	assert.Panics(t, func() { f.GetHead() })
}

func TestForwardListSerializeText(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(1)
	f.Push(2)
	require.NoError(t, f.SaveText("go_f.txt"))
	g := NewForwardList[int]()
	require.True(t, g.LoadText("go_f.txt"))
	assert.Equal(t, 1, g.Get(1))
	assert.Equal(t, 2, g.Get(2))
	os.Remove("go_f.txt")
}

func TestForwardListSerializeBin(t *testing.T) {
	f := NewForwardList[int]()
	f.Push(7)
	f.Push(8)
	require.NoError(t, f.SaveBin("go_f.bin"))
	g := NewForwardList[int]()
	require.True(t, g.LoadBin("go_f.bin"))
	assert.Equal(t, 7, g.Get(7))
	os.Remove("go_f.bin")
}

func TestForwardListLoadBadFile(t *testing.T) {
	f := NewForwardList[int]()
	assert.False(t, f.LoadText("nonexistent_xyz.txt"))
	assert.False(t, f.LoadBin("nonexistent_xyz.bin"))
}

// ========== DOUBLY LIST ==========

func TestDoublyListPushBothEnds(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(2)
	l.PushHead(1)
	l.Push(3)
	assert.Equal(t, 1, l.GetHead())
	assert.Equal(t, 3, l.GetTail())
}

func TestDoublyListPushBefore(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(3)
	l.PushBefore(3, 2)
	assert.Equal(t, 2, l.GetIdx(1))
	assert.Equal(t, 3, l.GetIdx(2))
}

func TestDoublyListPushAfter(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(3)
	l.PushAfter(1, 2)
	assert.Equal(t, 2, l.GetIdx(1))
	assert.Equal(t, 3, l.GetIdx(2))
}

func TestDoublyListDel(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.Del(2)
	assert.Panics(t, func() { l.Get(2) })
	assert.Equal(t, 1, l.Get(1))
	assert.Equal(t, 3, l.Get(3))
}

func TestDoublyListDelHead(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.DelHead()
	assert.Equal(t, 2, l.GetHead())
}

func TestDoublyListDelTail(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.DelTail()
	assert.Equal(t, 2, l.GetTail())
}

func TestDoublyListDelBefore(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.DelBefore(3)
	assert.Equal(t, 1, l.GetIdx(0))
	assert.Equal(t, 3, l.GetIdx(1))
}

func TestDoublyListDelAfter(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Push(3)
	l.DelAfter(1)
	assert.Equal(t, 1, l.GetIdx(0))
	assert.Equal(t, 3, l.GetIdx(1))
}

func TestDoublyListDelEmpty(t *testing.T) {
	l := NewDoublyList[int]()
	assert.NotPanics(t, func() { l.Del(1) })
	assert.NotPanics(t, func() { l.DelHead() })
	assert.NotPanics(t, func() { l.DelTail() })
}

func TestDoublyListGetNotFound(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	assert.Panics(t, func() { l.Get(99) })
}

func TestDoublyListGetIdx(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(10)
	l.Push(20)
	l.Push(30)
	assert.Equal(t, 10, l.GetIdx(0))
	assert.Equal(t, 20, l.GetIdx(1))
	assert.Equal(t, 30, l.GetIdx(2))
	assert.Panics(t, func() { l.GetIdx(5) })
}

func TestDoublyListGetHead(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	assert.Equal(t, 1, l.GetHead())
	assert.Panics(t, func() { NewDoublyList[int]().GetHead() })
}

func TestDoublyListGetTail(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	assert.Equal(t, 2, l.GetTail())
	assert.Panics(t, func() { NewDoublyList[int]().GetTail() })
}

func TestDoublyListClear(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(1)
	l.Push(2)
	l.Clear()
	assert.Panics(t, func() { l.GetHead() })
}

func TestDoublyListSerializeText(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(10)
	l.Push(20)
	require.NoError(t, l.SaveText("go_l.txt"))
	l2 := NewDoublyList[int]()
	require.True(t, l2.LoadText("go_l.txt"))
	assert.Equal(t, 10, l2.Get(10))
	assert.Equal(t, 20, l2.Get(20))
	os.Remove("go_l.txt")
}

func TestDoublyListSerializeBin(t *testing.T) {
	l := NewDoublyList[int]()
	l.Push(5)
	l.Push(6)
	require.NoError(t, l.SaveBin("go_l.bin"))
	l2 := NewDoublyList[int]()
	require.True(t, l2.LoadBin("go_l.bin"))
	assert.Equal(t, 6, l2.Get(6))
	os.Remove("go_l.bin")
}

func TestDoublyListLoadBadFile(t *testing.T) {
	l := NewDoublyList[int]()
	assert.False(t, l.LoadText("nonexistent_xyz.txt"))
	assert.False(t, l.LoadBin("nonexistent_xyz.bin"))
}

// ========== STACK ==========

func TestStackPushPopTop(t *testing.T) {
	s := NewStack[int]()
	s.Init(2)
	assert.Panics(t, func() { s.Peek() })
	assert.Panics(t, func() { s.Pop() })
	s.Push(1)
	s.Push(2)
	assert.Equal(t, 2, s.Peek())
	assert.Equal(t, 2, s.Pop())
	assert.Equal(t, 1, s.Peek())
	assert.Equal(t, 1, s.Len())
}

func TestStackPopToEmpty(t *testing.T) {
	s := NewStack[int]()
	s.Init(1)
	s.Push(1)
	assert.NotPanics(t, func() { s.Pop() })
	assert.Panics(t, func() { s.Pop() })
}

func TestStackResize(t *testing.T) {
	s := NewStack[int]()
	s.Init(1)
	for i := 0; i < 10; i++ {
		s.Push(i)
	}
	assert.Equal(t, 9, s.Peek())
	assert.Equal(t, 10, s.Len())
}

func TestStackClear(t *testing.T) {
	s := NewStack[int]()
	s.Init(2)
	s.Push(1)
	s.Push(2)
	s.Clear()
	assert.Equal(t, 0, s.Len())
	assert.Panics(t, func() { s.Peek() })
}

func TestStackSerializeText(t *testing.T) {
	s := NewStack[int]()
	s.Init(2)
	s.Push(1)
	s.Push(2)
	s.Push(3)
	require.NoError(t, s.SaveText("go_s.txt"))
	s2 := NewStack[int]()
	require.True(t, s2.LoadText("go_s.txt"))
	assert.Equal(t, 3, s2.Peek())
	os.Remove("go_s.txt")
}

func TestStackSerializeBin(t *testing.T) {
	s := NewStack[int]()
	s.Init(2)
	s.Push(1)
	s.Push(2)
	require.NoError(t, s.SaveBin("go_s.bin"))
	s2 := NewStack[int]()
	require.True(t, s2.LoadBin("go_s.bin"))
	assert.Equal(t, 2, s2.Peek())
	os.Remove("go_s.bin")
}

func TestStackLoadBadFile(t *testing.T) {
	s := NewStack[int]()
	assert.False(t, s.LoadText("nonexistent_xyz.txt"))
	assert.False(t, s.LoadBin("nonexistent_xyz.bin"))
}

// ========== QUEUE ==========

func TestQueuePushPopFront(t *testing.T) {
	q := NewQueue[int]()
	q.Init(2)
	assert.Panics(t, func() { q.Peek() })
	assert.Panics(t, func() { q.Pop() })
	q.Push(1)
	q.Push(2)
	assert.Equal(t, 1, q.Peek())
	assert.Equal(t, 1, q.Pop())
	assert.Equal(t, 2, q.Peek())
}

func TestQueuePopToEmpty(t *testing.T) {
	q := NewQueue[int]()
	q.Init(1)
	q.Push(1)
	assert.NotPanics(t, func() { q.Pop() })
	assert.Panics(t, func() { q.Pop() })
}

func TestQueueResize(t *testing.T) {
	q := NewQueue[int]()
	q.Init(1)
	for i := 0; i < 10; i++ {
		q.Push(i)
	}
	assert.Equal(t, 0, q.Peek())
	assert.Equal(t, 10, q.Len())
}

func TestQueueWrapAround(t *testing.T) {
	q := NewQueue[int]()
	q.Init(2)
	q.Push(1)
	q.Push(2)
	q.Pop()
	q.Push(3)
	assert.Equal(t, 2, q.Pop())
	assert.Equal(t, 3, q.Pop())
	assert.Equal(t, 0, q.Len())
}

func TestQueueClear(t *testing.T) {
	q := NewQueue[int]()
	q.Init(2)
	q.Push(1)
	q.Push(2)
	q.Clear()
	assert.Equal(t, 0, q.Len())
	assert.Panics(t, func() { q.Peek() })
}

func TestQueueSerializeText(t *testing.T) {
	q := NewQueue[int]()
	q.Init(2)
	q.Push(1)
	q.Push(2)
	q.Push(3)
	require.NoError(t, q.SaveText("go_q.txt"))
	q2 := NewQueue[int]()
	require.True(t, q2.LoadText("go_q.txt"))
	assert.Equal(t, 1, q2.Peek())
	os.Remove("go_q.txt")
}

func TestQueueSerializeBin(t *testing.T) {
	q := NewQueue[int]()
	q.Init(2)
	q.Push(1)
	q.Push(2)
	require.NoError(t, q.SaveBin("go_q.bin"))
	q2 := NewQueue[int]()
	require.True(t, q2.LoadBin("go_q.bin"))
	assert.Equal(t, 1, q2.Peek())
	os.Remove("go_q.bin")
}

func TestQueueLoadBadFile(t *testing.T) {
	q := NewQueue[int]()
	assert.False(t, q.LoadText("nonexistent_xyz.txt"))
	assert.False(t, q.LoadBin("nonexistent_xyz.bin"))
}

// ========== HASH TABLE ==========

func TestHashTableInsertFind(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("one")
	h.Add("two")
	assert.True(t, h.Contains("one"))
	assert.True(t, h.Contains("two"))
	assert.False(t, h.Contains("nope"))
}

func TestHashTableDelete(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("a")
	h.Add("k")
	assert.True(t, h.Contains("a"))
	h.Remove("a")
	assert.False(t, h.Contains("a"))
	assert.NotPanics(t, func() { h.Remove("nope") })
}

func TestHashTableCollisions(t *testing.T) {
	h := NewHashTable()
	h.Init(3)
	h.Add("a")
	h.Add("b")
	h.Add("c")
	assert.True(t, h.Contains("a"))
	assert.True(t, h.Contains("b"))
	assert.True(t, h.Contains("c"))
}

func TestHashTableDuplicate(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("a")
	h.Add("a")
	assert.True(t, h.Contains("a"))
}

func TestHashTableClear(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("a")
	h.Add("b")
	h.Clear()
	assert.False(t, h.Contains("a"))
	assert.False(t, h.Contains("b"))
}

func TestHashTableSerializeText(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("x")
	h.Add("y")
	require.NoError(t, h.SaveText("go_h.txt"))
	h2 := NewHashTable()
	require.True(t, h2.LoadText("go_h.txt"))
	assert.True(t, h2.Contains("x"))
	assert.True(t, h2.Contains("y"))
	os.Remove("go_h.txt")
}

func TestHashTableSerializeBin(t *testing.T) {
	h := NewHashTable()
	h.Init(7)
	h.Add("x")
	h.Add("yy")
	require.NoError(t, h.SaveBin("go_h.bin"))
	h2 := NewHashTable()
	require.True(t, h2.LoadBin("go_h.bin"))
	assert.True(t, h2.Contains("yy"))
	os.Remove("go_h.bin")
}

func TestHashTableLoadBadFile(t *testing.T) {
	h := NewHashTable()
	assert.False(t, h.LoadText("nonexistent_xyz.txt"))
	assert.False(t, h.LoadBin("nonexistent_xyz.bin"))
}

// ========== COMPLETE BINARY TREE ==========

func TestTreeInsertAndFind(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	assert.False(t, tr.Search(1))
	for i := 1; i <= 7; i++ {
		tr.Insert(i)
	}
	assert.True(t, tr.IsComplete())
	for i := 1; i <= 7; i++ {
		assert.True(t, tr.Search(i))
	}
	assert.False(t, tr.Search(99))
}

func TestTreeNotComplete(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	tr.Insert(1)
	tr.Insert(2)
	tr.Insert(3)
	tr.Insert(4)
	assert.True(t, tr.IsComplete())
}

func TestTreeClear(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	tr.Insert(1)
	tr.Insert(2)
	tr.Clear()
	assert.True(t, tr.IsComplete())
	assert.False(t, tr.Search(1))
	tr.Insert(42)
	assert.True(t, tr.Search(42))
}

func TestTreeEmpty(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	assert.True(t, tr.IsComplete())
	assert.False(t, tr.Search(1))
}

func TestTreeSerializeText(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	for i := 1; i <= 7; i++ {
		tr.Insert(i)
	}
	require.NoError(t, tr.SaveText("go_t.txt"))
	tr2 := NewCompleteBinaryTree[int]()
	require.True(t, tr2.LoadText("go_t.txt"))
	assert.True(t, tr2.IsComplete())
	assert.True(t, tr2.Search(7))
	os.Remove("go_t.txt")
}

func TestTreeSerializeBin(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	for i := 1; i <= 7; i++ {
		tr.Insert(i)
	}
	require.NoError(t, tr.SaveBin("go_t.bin"))
	tr2 := NewCompleteBinaryTree[int]()
	require.True(t, tr2.LoadBin("go_t.bin"))
	assert.True(t, tr2.IsComplete())
	assert.True(t, tr2.Search(7))
	os.Remove("go_t.bin")
}

func TestTreeLoadBadFile(t *testing.T) {
	tr := NewCompleteBinaryTree[int]()
	assert.False(t, tr.LoadText("nonexistent_xyz.txt"))
	assert.False(t, tr.LoadBin("nonexistent_xyz.bin"))
}
