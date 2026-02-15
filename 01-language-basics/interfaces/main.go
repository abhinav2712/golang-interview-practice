package main

import (
	"errors"
	"fmt"
)

func main() {
	fmt.Println("=== INTERFACES DEMO ===")
	demoInterfaces()
	
	fmt.Println("\n=== EMPTY INTERFACE ===")
	demoEmptyInterface()
	
	fmt.Println("\n=== COMPOSITION ===")
	demoComposition()
}

func demoInterfaces() {
	// Interface = contract with methods
	// Duck typing: "If it walks like a duck and quacks like a duck..."
	
	// Define interface
	type Writer interface {
		Write([]byte) (int, error)
	}
	
	type Reader interface {
		Read([]byte) (int, error)
	}
	
	// Both types implement both interfaces implicitly
	_ = Writer(nil)
	_ = Reader(nil)
	
	// Using interfaces
	var w Writer = &StringWriter{}
	n, err := w.Write([]byte("Hello"))
	fmt.Printf("Wrote %d bytes, err: %v\n", n, err)
	
	// Type assertion
	sw := w.(*StringWriter)
	fmt.Printf("Type assertion: %+v\n", sw)
	
	// Type switch
	identify(w)
}

type StringWriter struct {
	content string
}

func (sw *StringWriter) Write(data []byte) (int, error) {
	sw.content += string(data)
	return len(data), nil
}

func identify(i interface{}) {
	switch v := i.(type) {
	case nil:
		fmt.Println("nil interface")
	case *StringWriter:
		fmt.Printf("StringWriter: %+v\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

func demoEmptyInterface() {
	// interface{} = any type (before generics)
	// any = alias for interface{} (Go 1.18+)
	
	var i interface{} = 42
	fmt.Printf("Empty interface with int: %v\n", i)
	
	i = "hello"
	fmt.Printf("Empty interface with string: %v\n", i)
	
	i = []int{1, 2, 3}
	fmt.Printf("Empty interface with slice: %v\n", i)
	
	// Using any (preferred now)
	var a any = "world"
	_ = a
	
	// Printf uses empty interface internally
	fmt.Printf("Type: %T, Value: %v\n", i, i)
}

func demoComposition() {
	// Go doesn't have inheritance, it has COMPOSITION
	
	// Embedded struct (like inheritance)
	type Animal struct {
		Name string
		Age  int
	}
	
	type Dog struct {
		Animal       // Embedded - "is-a" relationship
		Breed string
	}
	
	d := Dog{
		Animal: Animal{Name: "Buddy", Age: 3},
		Breed:  "Golden Retriever",
	}
	
	fmt.Printf("Dog: %+v\n", d)
	fmt.Printf("Name (embedded): %s\n", d.Name) // Access embedded directly
	
	// Interface composition
	type ReadWriteCloser interface {
		Reader
		Writer
		Close() error
	}
	
	_ = ReadWriteCloser(nil)
}

// Error handling - Go's philosophy
func demoErrorHandling() {
	// Go doesn't have try-catch
	// Instead: if err != nil
	
	result, err := riskyOperation()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	fmt.Printf("Result: %d\n", result)
	
	// Wrapping errors (Go 1.13+)
	err = doSomething()
	if err != nil {
		// Use %w to wrap errors
		fmt.Printf("Wrapped error: %v\n", fmt.Errorf("doSomething failed: %w", err))
	}
	
	// errors.Is() and errors.As()
	err = errors.New("original error")
	wrapped := fmt.Errorf("wrapped: %w", err)
	
	if errors.Is(wrapped, err) {
		fmt.Println("errors.Is works!")
	}
	
	// Custom error types
	_, err = divide(10, 0)
	if err != nil {
		var de *DivisionError
		if errors.As(err, &de) {
			fmt.Printf("Division error: %s\n", de)
		}
	}
}

func riskyOperation() (int, error) {
	return 42, nil
}

func doSomething() error {
	return errors.New("inner error")
}

type DivisionError struct {
	Dividend int
	Divisor  int
}

func (e *DivisionError) Error() string {
	return fmt.Sprintf("cannot divide %d by %d", e.Dividend, e.Divisor)
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, &DivisionError{Dividend: a, Divisor: b}
	}
	return a / b, nil
}
