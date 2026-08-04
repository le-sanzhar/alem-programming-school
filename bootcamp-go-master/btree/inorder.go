package btree

func dfsInOrder(b *BTreeNode, fn func(n *BTreeNode)) {
	if b == nil {
		return
	}
	dfsInOrder(b.Left, fn)
	fn(b)
	dfsInOrder(b.Right, fn)
}

func (b *BTree) InOrderTraversal(fn func(n *BTreeNode)) {
	dfsInOrder(b.Root, fn)
}
