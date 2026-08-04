package btree

func (b *BTree) PostOrderTraversal(fn func(n *BTreeNode)) {
	dfsPostOrder(b.Root, fn)
}

func dfsPostOrder(bNode *BTreeNode, fn func(n *BTreeNode)) {
	if bNode == nil {
		return
	}

	dfsPostOrder(bNode.Left, fn)
	dfsPostOrder(bNode.Right, fn)
	fn(bNode)
}
