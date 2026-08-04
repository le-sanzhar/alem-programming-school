package btree

func dfsCloneBtree(bNode *BTreeNode, myNode *BTreeNode) {
	if bNode.Left == nil && bNode.Right == nil {
		return
	}
	if bNode.Left != nil {
		myNode.Left = &BTreeNode{
			Parent: myNode,
			Left:   nil,
			Right:  nil,
			Value:  bNode.Left.Value,
		}
		dfsCloneBtree(bNode.Left, myNode.Left)
	}
	if bNode.Right != nil {
		myNode.Right = &BTreeNode{
			Parent: myNode,
			Left:   nil,
			Right:  nil,
			Value:  bNode.Right.Value,
		}
		dfsCloneBtree(bNode.Right, myNode.Right)
	}
}

func (b *BTree) Clone() *BTree {
	myBtree := BTree{
		Root: &BTreeNode{
			Parent: nil,
			Left:   nil,
			Right:  nil,
			Value:  b.Root.Value,
		},
	}
	dfsCloneBtree(b.Root, myBtree.Root)
	return &myBtree
}
