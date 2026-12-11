package main

import (
	"container/list"
	"fmt"
	"slices"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func zigzagLevelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	dir := true
	res := make([][]int, 0)

	q := list.New()
	q.PushBack(root)
	for q.Len() > 0 {
		n := q.Len()
		temp := make([]int, 0)
		for i := 0; i < n; i++ {
			front := q.Remove(q.Front())
			node := front.(*TreeNode)
			temp = append(temp, node.Val)
			if node.Left != nil {
				q.PushBack(node.Left)
			}
			if node.Right != nil {
				q.PushBack(node.Right)
			}
		}
		if !dir {
			slices.Reverse(temp)
		}
		res = append(res, temp)
		dir = !dir
	}
	return res
}

func main() {
	root := TreeNode{Val: 3,
		Left: &TreeNode{
			Val: 9,
		}, Right: &TreeNode{
			Val: 20,
			Left: &TreeNode{
				Val: 15,
			},
			Right: &TreeNode{
				Val: 7,
			}},
	}
	res := zigzagLevelOrder(&root)
	fmt.Printf("%v", res)
}
