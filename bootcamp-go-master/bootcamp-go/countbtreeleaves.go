package bootcamp

import (
	"bootcamp/btree"
)

func CountBtreeLeaves(b *btree.BTree) int {
	a := []*btree.BTreeNode{}
	a = append(a, b.Root)
	count := 0
	for len(a) > 0 {
		node := a[0]
		a = a[1:]

		if node.Left == nil && node.Right == nil {
			count++
		}
		if node.Left != nil {
			a = append(a, node.Left)
		}

		if node.Right != nil {
			a = append(a, node.Right)
		}
	}

	return count
}
