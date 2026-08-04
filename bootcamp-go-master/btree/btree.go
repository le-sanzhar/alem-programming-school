package btree

type BTree struct {
	Root *BTreeNode
}

type BTreeNode struct {
	Parent      *BTreeNode
	Left, Right *BTreeNode
	Value       int
}

func NewBTree() *BTree {
	return &BTree{
		Root: nil,
	}
}

func (b *BTree) ReplaceOrInsert(v int) {
	if b.Root == nil {
		b.Root = &BTreeNode{
			Parent: nil,
			Left:   nil,
			Right:  nil,
			Value:  v,
		}
		return
	}

	rec(b.Root, v)
}

func rec(bNode *BTreeNode, num int) {
	if bNode.Value == num {
		return
	}

	if bNode.Value > num && bNode.Left == nil {
		bNode.Left = &BTreeNode{
			Parent: bNode,
			Left:   nil,
			Right:  nil,
			Value:  num,
		}
		return
	}

	if bNode.Value < num && bNode.Right == nil {
		bNode.Right = &BTreeNode{
			Parent: bNode,
			Left:   nil,
			Right:  nil,
			Value:  num,
		}
		return
	}

	if bNode.Value > num {
		rec(bNode.Left, num)
	}

	if bNode.Value < num {
		rec(bNode.Right, num)
	}
}
