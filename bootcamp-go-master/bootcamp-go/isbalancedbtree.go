package bootcamp

import (
	"bootcamp/btree"
)

func bfsCheckBalance(b *btree.BTreeNode) int {
	a := []*btree.BTreeNode{}
	a = append(a, b)
	count := 0
	for len(a) > 0 {
		node := a[0]
		a = a[1:]

		if node.Left != nil {
			a = append(a, node.Left)
			count++
		}
		if node.Right != nil {
			a = append(a, node.Right)
			count++
		}
	}
	return count
}

func IsBalancedBtree(b *btree.BTree) bool {
	countLeft := bfsCheckBalance(b.Root.Left)
	countRight := bfsCheckBalance(b.Root.Right)

	result := countLeft - countRight

	if -1 <= result && result <= 1 {
		return true
	}
	return false
}
