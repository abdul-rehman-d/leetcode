package linked_list_cycle

import (
	"testing"
)

type TestCase struct {
	Input  []int
	Pos    int
	Output bool
}

func newCycleListNode(rawList []int, pos int) *ListNode {
	if len(rawList) == 0 {
		return nil
	}

	head := &ListNode{}
	x := head
	var cycleStart *ListNode

	for i, v := range rawList {
		x.Val = v
		if i == pos {
			cycleStart = x
		}
		if i != len(rawList)-1 {
			x.Next = &ListNode{}
			x = x.Next
		}
	}
	x.Next = cycleStart

	return head
}

func TestMain(t *testing.T) {
	testCases := []TestCase{
		{Input: []int{3, 2, 0, -4}, Pos: 1, Output: true},
		{Input: []int{1, 2}, Pos: 0, Output: true},
		{Input: []int{1}, Pos: -1, Output: false},
	}
	for _, tc := range testCases {
		input := newCycleListNode(tc.Input, tc.Pos)
		result := LinkedListCycle(input)
		if result != tc.Output {
			t.Logf("\nInput: %+v\nExpected: %+v\nActual: %+v", tc.Input, tc.Output, result)
			t.Fail()
		}
	}
}
