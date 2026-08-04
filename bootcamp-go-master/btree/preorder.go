package btree

func dfsPreOrder(b *BTreeNode, fn func(n *BTreeNode)) {
	if b == nil {
		return
	}
	fn(b)
	dfsPreOrder(b.Left, fn)
	dfsPreOrder(b.Right, fn)
}

func (b *BTree) PreOrderTraversal(fn func(n *BTreeNode)) {
	dfsPreOrder(b.Root, fn)
}
