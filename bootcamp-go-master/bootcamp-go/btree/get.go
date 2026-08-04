package btree

func (b *BTree) Get(value int) *BTreeNode {
	var target *BTreeNode

	dfs(b.Root, &target, value)
	return target
}

func dfs(bNode *BTreeNode, target **BTreeNode, num int) {
	if bNode == nil {
		return
	}
	if bNode.Value == num {
		*target = bNode
		return
	}
	dfs(bNode.Left, target, num)
	dfs(bNode.Right, target, num)
}
