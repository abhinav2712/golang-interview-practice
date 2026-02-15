package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== SINGLETON (sync.Once) ===")
	s1 := GetInstance()
	s2 := GetInstance()
	fmt.Printf("Same instance: %v\n", s1 == s2)
	
	fmt.Println("\n=== FACTORY PATTERN ===")
	creator := &ConcreteCreator{}
	product := creator.FactoryMethod()
	fmt.Printf("Product: %s\n", product.Operation())
	
	fmt.Println("\n=== FUNCTIONAL OPTIONS PATTERN ===")
	server := NewServer(
		WithPort(9090),
		WithTimeout(30),
		WithMaxConnections(100),
	)
	fmt.Printf("Server config: %+v\n", server)
}

// === SINGLETON ===
// Thread-safe singleton using sync.Once

type Database struct {
	connection string
}

var (
	db     *Database
	dbOnce sync.Once
)

func GetInstance() *Database {
	dbOnce.Do(func() {
		db = &Database{connection: "localhost:5432"}
	})
	return db
}

// === FACTORY PATTERN ===

type Product interface {
	Operation() string
}

type ConcreteProduct struct{}

func (p *ConcreteProduct) Operation() string {
	return "ConcreteProduct operation"
}

type Creator interface {
	FactoryMethod() Product
}

type ConcreteCreator struct{}

func (c *ConcreteCreator) FactoryMethod() Product {
	return &ConcreteProduct{}
}

// === FUNCTIONAL OPTIONS PATTERN ===
// Preferred way to configure structs in Go

type Server struct {
	Port            int
	Timeout         int
	MaxConnections  int
	EnableTLS       bool
}

type Option func(*Server)

func WithPort(port int) Option {
	return func(s *Server) {
		s.Port = port
	}
}

func WithTimeout(timeout int) Option {
	return func(s *Server) {
		s.Timeout = timeout
	}
}

func WithMaxConnections(max int) Option {
	return func(s *Server) {
		s.MaxConnections = max
	}
}

func WithTLS(enabled bool) Option {
	return func(s *Server) {
		s.EnableTLS = enabled
	}
}

func NewServer(opts ...Option) *Server {
	s := &Server{
		Port:           8080,
		Timeout:        10,
		MaxConnections: 50,
		EnableTLS:      false,
	}
	
	for _, opt := range opts {
		opt(s)
	}
	
	return s
}
