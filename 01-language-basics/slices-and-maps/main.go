package main

import "fmt"

func main() {
	fmt.Println("=== SLICES DEMO ===")
	demoSlices()

	fmt.Println("\n=== MAPS DEMO ===")
	demoMaps()

	fmt.Println("\n=== STRINGS DEMO ===")
	demoStrings()
}

func demoSlices() {
	// A slice is a lightweight data structure that provides
	// a view into an underlying array.
	// It has 3 components: pointer to array, length, capacity

	// Creating a slice
	s := []int{1, 2, 3, 4, 5}
	fmt.Printf("Slice: %v, Len: %d, Cap: %d\n", s, len(s), cap(s))

	// Slicing operations
	fmt.Printf("s[1:3]: %v\n", s[1:3])  // [2, 3]
	fmt.Printf("s[:3]: %v\n", s[:3])    // [1, 2, 3]
	fmt.Printf("s[1:]: %v\n", s[1:])    // [2, 3, 4, 5]

	// append() - increases length, may increase capacity
	s = append(s, 6)
	fmt.Printf("After append(6): %v, Len: %d, Cap: %d\n", s, len(s), cap(s))

	// make() - creates slice with specific length and capacity
	slice := make([]int, 3, 5) // length=3, capacity=5
	fmt.Printf("make([]int, 3, 5): %v, Len: %d, Cap: %d\n", slice, len(slice), cap(slice))

	// Copy
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	fmt.Printf("copy result: %v\n", dst)

	// IMPORTANT: Slices are REFERENCE TYPES
	// When passed to functions, they share the same underlying array
	original := []int{1, 2, 3, 4, 5}
	modifySlice(original)
	fmt.Printf("After modifySlice: %v\n", original)
}

func modifySlice(s []int) {
	// This modifies the original slice's underlying array
	s[0] = 100
	// However, if we append and exceed capacity, a NEW array is created
	s = append(s, 6) // This creates a new backing array
	s[0] = 200        // This only affects the local copy
	fmt.Printf("Inside function: %v\n", s)
}

func demoMaps() {
	// Maps are hash tables - key-value pairs
	// Creating a map
	m := map[string]int{
		"apple":  5,
		"banana": 3,
		"orange": 8,
	}
	fmt.Printf("Map: %v\n", m)

	// Accessing values
	price, exists := m["apple"]
	fmt.Printf("apple price: %d, exists: %v\n", price, exists)

	// Missing key - zero value
	missing := m["grape"]
	fmt.Printf("grape (missing): %d\n", missing)

	// Adding/updating
	m["grape"] = 7
	delete(m, "banana")

	// Iterating (order is random)
	fmt.Println("Map iteration:")
	for key, value := range m {
		fmt.Printf("  %s: %d\n", key, value)
	}

	// IMPORTANT: Maps are reference types
	// make() for empty map
	emptyMap := make(map[string]int)
	_ = emptyMap

	// Map internals:
	// - Hash map with buckets
	// - When buckets overflow, they chain
	// - When load factor > 6.5, Go evacuates (rehashes) to larger buckets
	// - This is why iteration order is random
}

func demoStrings() {
	// Strings in Go are immutable UTF-8 encoded byte slices
	// Internally: pointer to byte array + length

	s := "Hello, 世界"
	fmt.Printf("String: %s, Len (bytes): %d\n", s, len(s))

	// Indexing gives bytes, not characters
	fmt.Printf("First byte: %d\n", s[0]) // 72 (H)

	// Rune = UTF-32 code point
	// Convert to []rune for character iteration
	runes := []rune(s)
	fmt.Printf("Rune slice: %v, Len: %d\n", runes, len(runes))

	// Iterate over runes
	fmt.Println("Character iteration:")
	for i, r := range s {
		fmt.Printf("  Index: %d, Rune: %c\n", i, r)
	}

	// String operations
	s2 := "hello"
	s3 := "world"
	concatenated := s2 + "," + s3
	fmt.Printf("Concatenated: %s\n", concatenated)

	// Substring (uses same underlying bytes)
	sub := s[0:5]
	fmt.Printf("Substring: %s\n", sub)
}
