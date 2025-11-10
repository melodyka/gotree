package main

import (
	"fmt"
	"reflect"
	_ "reflect"
)

type TreeNode struct {
	Val   interface{}
	Left  *TreeNode
	Right *TreeNode
}

type Tree struct {
	root *TreeNode
}

func NewTree() *Tree {
	return &Tree{}
}

func NewTreeNode(data interface{}) *TreeNode {
	return &TreeNode{
		Val:   data,
		Left:  nil,
		Right: nil,
	}
}

var queue []*TreeNode

func (t *Tree) appendNode(data interface{}) {
	cur := t.root
	if cur == nil {
		t.root = NewTreeNode(data)
		return
	}
	queue = append(queue, cur)
	for len(queue) > 0 {
		cur := queue[0]

		queue = queue[1:]
		if cur.Left != nil {
			queue = append(queue, cur.Left)

		} else {
			cur.Left = NewTreeNode(data)
			return
		}
		if cur.Right != nil {
			queue = append(queue, cur.Right)
		} else {
			cur.Right = NewTreeNode(data)
			break
		}
	}

}

func traverse(root *TreeNode) {
	if root.Val == nil {
		fmt.Println('#')
		return
	}
	fmt.Println(root.Val)
	// 前序位置的代码
	traverse(root.Left)
	traverse(root.Right)
}

func main() {
	t := &Tree{}
	data := []interface{}{1, 2, 3, 4, 5}
	//root := CreateTree(data)
	//fmt.Println(root)
	//fmt.Println(reflect.TypeOf(data))
	//fmt.Println(reflect.ValueOf(data))
	for _, d := range data {
		t.appendNode(d)
	}
	fmt.Println(reflect.TypeOf(queue))
	fmt.Println(reflect.ValueOf(queue))

	//traverse(queue)
	//fmt.Println(t.root.Val)
	//fmt.Println(t.root.Left)
	//fmt.Println(t.root.Right)
}
