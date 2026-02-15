package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

var (
	cpuprofile = "cpu.prof"
	memprofile = "mem.prof"
)

func main() {
	// Enable pprof endpoints
	go func() {
		fmt.Println("pprof server at http://localhost:6060/debug/pprof/")
		// http.ListenAndServe("localhost:6060", nil)
	}()

	// Write CPU profile
	f, err := os.Create(cpuprofile)
	if err != nil {
		fmt.Println(err)
		return
	}
	pprof.StartCPUProfile(f)
	defer pprof.StopCPUProfile()

	// Do some work
	for i := 0; i < 5; i++ {
		work()
	}

	// Write memory profile
	mf, err := os.Create(memprofile)
	if err != nil {
		fmt.Println(err)
		return
	}
	pprof.WriteHeapProfile(mf)
	mf.Close()

	// Analyze with:
	// go tool pprof cpu.prof
	// (then type: top, web, list work)
}

func work() {
	// Simulate CPU work
	sum := 0
	for i := 0; i < 10000000; i++ {
		sum += i
	}

	// Allocate memory
	_ = make([]byte, 10000)

	// Force GC
	runtime.GC()
	time.Sleep(100 * time.Millisecond)
}
