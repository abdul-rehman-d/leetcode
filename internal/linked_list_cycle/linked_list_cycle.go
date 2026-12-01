package linked_list_cycle

import (
	"github.com/abdul-rehman-d/leetcode/internal/common"
)

type ListNode = common.ListNode

func LinkedListCycle(head *ListNode) bool {
	s, f := head, head
	skip := true
	for {
		if f == nil || s == nil {
			break
		}
		if !skip && f == s {
			return true
		}
		f = f.Next
		if !skip {
			s = s.Next
		}
		skip = !skip
	}

	return false
}
