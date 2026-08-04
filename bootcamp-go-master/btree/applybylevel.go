package btree

func (b *BTree) ApplyByLevel(fn func(node *BTreeNode, level int)) {
	m := make(map[int][]*BTreeNode)
	foo(b.Root, 0, m)
	for k, r := range m {
		for _, val := range r {
			fn(val, k)
		}
	}
}

func foo(n *BTreeNode, level int, m map[int][]*BTreeNode) {
	if n == nil {
		return
	}
	m[level] = append(m[level], n)
	foo(n.Left, level+1, m)
	foo(n.Right, level+1, m)
}
