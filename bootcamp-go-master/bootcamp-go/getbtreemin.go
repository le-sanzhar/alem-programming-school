package bootcamp

import "bootcamp/btree"

func GetMin(b *btree.BTree) *btree.BTreeNode {
	minNum := b.Root
	for minNum.Left != nil {
		minNum = minNum.Left
	}

	return minNum
}
