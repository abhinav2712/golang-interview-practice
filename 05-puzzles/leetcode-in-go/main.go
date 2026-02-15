package main

import "fmt"

func main() {
	fmt.Println("=== TWO SUM ===")
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	
	fmt.Println("\n=== REVERSE LINKED LIST ===")
	head := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3}}}
	printList(reverseList(head))
	
	fmt.Println("\n=== BINARY TREE TRAVERSALS ===")
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{Val: 2, Left: &TreeNode{Val: 4}, Right: &TreeNode{Val: 5}},
		Right: &TreeNode{Val: 3, Left: &TreeNode{Val: 6}, Right: &TreeNode{Val: 7}},
	}
	
	fmt.Print("Inorder: ")
	inorderTraversal(root)
	fmt.Println()
	
	fmt.Print("Preorder: ")
	preorderTraversal(root)
	fmt.Println()
	
	fmt.Print("Postorder: ")
	postorderTraversal(root)
	fmt.Println()
	
	fmt.Println("\n=== VALID PARENTHESES ===")
	fmt.Println(isValid("()[]{}"))
	fmt.Println(isValid("(]"))
	
	fmt.Println("\n=== MERGE TWO SORTED LISTS ===")
	l1 := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 4}}}
	l2 := &ListNode{Val: 1, Next: &ListNode{Val: 3, Next: &ListNode{Val: 4}}}
	printList(mergeTwoLists(l1, l2))
	
	fmt.Println("\n=== MAX DEPTH BINARY TREE ===")
	fmt.Printf("Max depth: %d\n", maxDepth(root))
	
	fmt.Println("\n=== CLIMBING STAIRS ===")
	fmt.Printf("Climb(5): %d\n", climbStairs(5))
}

// 1. Two Sum - O(n) time, O(n) space
func twoSum(nums []int, target int) []int {
	m := make(map[int]int)
	for i, n := range nums {
		if j, ok := m[target-n]; ok {
			return []int{j, i}
		}
		m[n] = i
	}
	return nil
}

// ListNode for linked list problems
type ListNode struct {
	Val  int
	Next *ListNode
}

// 206. Reverse Linked List
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	curr := head
	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}
	return prev
}

// TreeNode for binary tree problems
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// 94. Binary Tree Inorder Traversal (Left, Root, Right)
func inorderTraversal(root *TreeNode) {
	if root == nil {
		return
	}
	inorderTraversal(root.Left)
	fmt.Printf("%d ", root.Val)
	inorderTraversal(root.Right)
}

// 144. Binary Tree Preorder Traversal (Root, Left, Right)
func preorderTraversal(root *TreeNode) {
	if root == nil {
		return
	}
	fmt.Printf("%d ", root.Val)
	preorderTraversal(root.Left)
	preorderTraversal(root.Right)
}

// 145. Binary Tree Postorder Traversal (Left, Right, Root)
func postorderTraversal(root *TreeNode) {
	if root == nil {
		return
	}
	postorderTraversal(root.Left)
	postorderTraversal(root.Right)
	fmt.Printf("%d ", root.Val)
}

// 20. Valid Parentheses
func isValid(s string) bool {
	stack := []rune{}
	m := map[rune]rune{')': '(', ']': '[', '}': '{'}
	
	for _, c := range s {
		if closing, ok := m[c]; ok {
			if len(stack) == 0 || stack[len(stack)-1] != closing {
				return false
			}
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, c)
		}
	}
	return len(stack) == 0
}

// 21. Merge Two Sorted Lists
func mergeTwoLists(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	curr := dummy
	
	for l1 != nil && l2 != nil {
		if l1.Val < l2.Val {
			curr.Next = l1
			l1 = l1.Next
		} else {
			curr.Next = l2
			l2 = l2.Next
		}
		curr = curr.Next
	}
	
	if l1 != nil {
		curr.Next = l1
	}
	if l2 != nil {
		curr.Next = l2
	}
	
	return dummy.Next
}

// 104. Maximum Depth of Binary Tree
func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	left := maxDepth(root.Left)
	right := maxDepth(root.Right)
	if left > right {
		return left + 1
	}
	return right + 1
}

// 70. Climbing Stairs (Fibonacci)
func climbStairs(n int) int {
	if n <= 2 {
		return n
	}
	
	prev, curr := 1, 2
	for i := 3; i <= n; i++ {
		prev, curr = curr, prev+curr
	}
	return curr
}

func printList(node *ListNode) {
	for node != nil {
		fmt.Printf("%d -> ", node.Val)
		node = node.Next
	}
	fmt.Println("nil")
}
