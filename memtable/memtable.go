package memtable

import (
	"bytes"
)

type color bool

type RBTree struct {
    Root *RBTreeNode
}

type RBTreeNode struct {
    K, V   []byte
    Color  color
    Parent *RBTreeNode
    Left   *RBTreeNode
    Right  *RBTreeNode
}

const (black, red color = true, false)

func BST(mt *RBTreeNode, k []byte) (*RBTreeNode, error) {
	if (bytes.Equal(mt.K, k)) {
		return mt, nil
	}
	if (bytes.Compare(mt.K, k)  == -1) {
		// root.k is less than k
		if(mt.Right != nil) {
			return BST(mt.Right, k)
		}
		return mt.Right, nil
	}
	if (bytes.Compare(mt.K, k) == +1) {
		// root.k is larger than k
		if(mt.Left != nil) {
			return BST(mt.Left, k)
		}
		return mt.Left, nil
	}
	return nil, nil
}

func Recolor(mt *RBTreeNode) {

}

func (mt *RBTree)Insert(k, v  []byte) {
	// if root is nil, init it
	if (mt.Root == nil) {
		mt.Root = &RBTreeNode{
			K: k,
			V: v,
			Color: true,
		}
	}

	// search for node to see the location
	// node, err := BST(mt.Root, k)

	// if err != nil {
	// 	fmt.Printf("Node with key %s is not found in Tree", string(k))
	// }

	rootNode := mt.Root

	for(rootNode != nil) {
		if(bytes.Equal(rootNode.K, k)) {
			// update value
			rootNode.V = v
			return
		}
		if(bytes.Compare(rootNode.K, k) == -1) {
			// root.k is less than k
			if(rootNode.Right != nil) {
				rootNode = rootNode.Right
			} else {
				rootNode.Right = &RBTreeNode{
					K: k,
					V: v,
					Color: false,
					Parent: rootNode,
				}
				break
			}
		}
		if(bytes.Compare(rootNode.K, k) == +1) {
			// root.k is larger than k
			if(rootNode.Left != nil) {
				rootNode = rootNode.Left
			} else {
				rootNode.Left = &RBTreeNode{
					K: k,
					V: v,
					Color: false,
					Parent: rootNode,
				}
				break
			}
		}
	}

	// recolor
}
