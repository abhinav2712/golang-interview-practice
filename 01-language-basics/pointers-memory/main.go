package main

import "fmt"

func main() {
	fmt.Println("=== POINTERS & MEMORY DEMO ===")
	demoPointers()
	
	fmt.Println("\n=== STACK VS HEAP ===")
	demoStackHeap()
	
	fmt.Println("\n=== ESCAPE ANALYSIS ===")
	demoEscapeAnalysis()
}

func demoPointers() {
	// Pointers store memory addresses
	// Go has & (address-of) and * (dereference)
	
	i := 42
	p := &i // p is a pointer to i
	
	fmt.Printf("i = %d, p = %p, *p = %d\n", i, p, *p)
	
	// Modifying value through pointer
	*p = 100
	fmt.Printf("After *p = 100: i = %d\n", i)
	
	// new() - allocates memory and returns pointer
	p2 := new(int)
	*p2 = 50
	fmt.Printf("new(int): %d\n", *p2)
	
	// NO POINTER ARITHMETIC in Go
	// This is intentional for safety and simplicity
	// If you need array indexing, use slices
	
	// Passing pointers to functions
	x := 10
	double(&x)
	fmt.Printf("After double(&x): x = %d\n", x)
}

func double(n *int) {
	*n = *n * 2
}

// Stack vs Heap:
// - Stack: fast, automatic allocation/deallocation
//   Used for local variables with known lifetime
// - Heap: slower, managed by GC
//   Used for values that escape the function

func demoStackHeap() {
	// These go on STACK (doesn't escape)
	a := 1
	b := 2
	c := a + b
	fmt.Printf("Stack variables: a=%d, b=%d, c=%d\n", a, b, c)
	
	// This goes on HEAP (escapes - returned pointer)
	p := createPointer()
	fmt.Printf("Heap variable: *p = %d\n", *p)
	
	// More heap examples:
	// - Interface values
	// - Slices returned from functions
	// - Maps and channels
}

func createPointer() *int {
	i := 42 // This escapes to heap!
	return &i
	// Go's compiler determines this automatically
}

// Escape Analysis:
// go build -gcflags="-m" shows where variables escape

func demoEscapeAnalysis() {
	// Run: go build -gcflags="-m" this_file.go
	// Look for "moved to heap" messages
	
	// Example 1: No escape
	x := 10
	_ = x
	
	// Example 2: Escapes (returned)
	y := returnInt()
	fmt.Println(y)
}

func returnInt() int {
	z := 100 // This escapes because it's returned
	return z
}
