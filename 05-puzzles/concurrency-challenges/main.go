package main

import (
	"container/list"
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== LRU CACHE ===")
	lruDemo()
	
	fmt.Println("\n=== LINKED LIST ===")
	linkedListDemo()
	
	fmt.Println("\n=== CONCURRENCY PUZZLE ===")
	printEvenOdd()
}

type LRUCache struct {
	mu       sync.Mutex
	capacity int
	cache    map[int]*list.Element
	list     *list.List
}

type entry struct {
	key   int
	value int
}

func NewLRUCache(capacity int) *LRUCache {
	return &LRUCache{
		capacity: capacity,
		cache:    make(map[int]*list.Element),
		list:     list.New(),
	}
}

func (c *LRUCache) Get(key int) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if elem, ok := c.cache[key]; ok {
		c.list.MoveToFront(elem)
		return elem.Value.(*entry).value, true
	}
	return -1, false
}

func (c *LRUCache) Put(key, value int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if elem, ok := c.cache[key]; ok {
		elem.Value.(*entry).value = value
		c.list.MoveToFront(elem)
		return
	}
	
	elem := c.list.PushFront(&entry{key, value})
	c.cache[key] = elem
	
	if c.list.Len() > c.capacity {
		back := c.list.Back()
		if back != nil {
			e := back.Value.(*entry)
			delete(c.cache, e.key)
			c.list.Remove(back)
		}
	}
}

func lruDemo() {
	cache := NewLRUCache(3)
	
	cache.Put(1, 1)
	cache.Put(2, 2)
	cache.Put(3, 3)
	
	fmt.Printf("Get(1): %d (exists: %v)\n", cache.Get(1))
	
	cache.Put(4, 4) // Evicts key 2
	
	fmt.Printf("Get(2): %d (exists: %v)\n", cache.Get(2))
	fmt.Printf("Get(3): %d (exists: %v)\n", cache.Get(3))
}

// Singly linked list node
type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseLinkedList(head *ListNode) *ListNode {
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

func linkedListDemo() {
	// Create: 1 -> 2 -> 3 -> 4 -> 5
	head := &ListNode{Val: 1,
		Next: &ListNode{Val: 2,
			Next: &ListNode{Val: 3,
				Next: &ListNode{Val: 4,
					Next: &ListNode{Val: 5}}}}}
	
	fmt.Print("Original: ")
	printList(head)
	
	reversed := reverseLinkedList(head)
	fmt.Print("Reversed: ")
	printList(reversed)
}

func printList(node *ListNode) {
	for node != nil {
		fmt.Printf("%d -> ", node.Val)
		node = node.Next
	}
	fmt.Println("nil")
}

// Concurrency Puzzle: Print 1-20, even by one goroutine, odd by another
func printEvenOdd() {
	ch := make(chan int)
	
	go func() {
		for i := 1; i <= 20; i += 2 {
			fmt.Printf("Odd: %d\n", i)
			ch <- i + 1
		}
	}()
	
	go func() {
		for {
			val := <-ch
			if val > 20 {
				return
			}
			fmt.Printf("Even: %d\n", val)
		}
	}()
	
	// Wait a bit for output
	fmt.Scanln()
}
