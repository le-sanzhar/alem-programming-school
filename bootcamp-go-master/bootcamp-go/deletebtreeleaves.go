package bootcamp

import (
	"bootcamp/btree"
)

func dfsDeleteLeaves(bNode *btree.BTreeNode) bool {
	if bNode.Left == nil && bNode.Right == nil {
		return false
	}
	if bNode.Left != nil && !dfsDeleteLeaves(bNode.Left) {
		bNode.Left = nil
	}
	if bNode.Right != nil && !dfsDeleteLeaves(bNode.Right) {
		bNode.Right = nil
	}
	return true
}

func DeleteBtreeLeaves(b *btree.BTree) {
	if !dfsDeleteLeaves(b.Root) {
		b.Root = nil
	}
}
