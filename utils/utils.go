package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
)

type JSON map[string]any

type Operation byte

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

const (
	OpNone		Operation = 0b00
	OpRead		Operation = 0b01
	OpWrite 	Operation = 0b10
	OpDelete	Operation = 0b11
)

func GetGosilverState(dbPath string) (JSON, error) {
	f, err := os.OpenFile(dbPath, os.O_RDWR, 0644)

	if err != nil {
		log.Fatal("Error while opening file")
		return nil, err
	}

	defer f.Close()

	rawState, err := io.ReadAll(f)

	if err != nil {
		log.Fatal("Error while reading the content of file")
		return nil, err
	}

	var parsedState map[string]any
	err = json.Unmarshal([]byte(string(rawState)), &parsedState)
	if err != nil {
		log.Fatal("Error while parsing file content to JSON", err)
		return nil, err
	}

	return parsedState, nil
}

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
	node, err := BST(mt.Root, k)

	if err != nil {
		fmt.Printf("Node with key %s is not found in Tree", string(k))
	}

	//insert node
	if (node == nil) {
		
	}

	// recolor
}
