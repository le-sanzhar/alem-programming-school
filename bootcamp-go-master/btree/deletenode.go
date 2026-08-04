package btree

func (b *BTree) DeleteNode(value int) {
	dfsDeleteNode(b.Root, value)
}

func dfsDeleteNode(root *BTreeNode, key int) *BTreeNode {
	if root == nil {
		return root
	} else if root.Value < key {
		root.Right = dfsDeleteNode(root.Right, key)
	} else if root.Value > key {
		root.Left = dfsDeleteNode(root.Left, key)
	} else {
		if root.Left == nil && root.Right == nil {
			return nil
		} else if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		} else {

			root.Value = findMin(root.Right)
			root.Right = dfsDeleteNode(root.Right, root.Value)
		}
	}
	return root
}

func findMin(node *BTreeNode) int {
	minVal := node.Value
	for node != nil {
		if node.Value < minVal {
			minVal = node.Value
		}
		node = node.Left
	}
	return minVal
}
