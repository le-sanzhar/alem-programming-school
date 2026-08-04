package bootcamp

import (
	"bootcamp/btree"
)

func GetMax(b *btree.BTree) *btree.BTreeNode {
	maxNum := b.Root
	for maxNum.Right != nil {
		maxNum = maxNum.Right
	}

	return maxNum
}
