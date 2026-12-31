package runtime

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"runtime/trace"
	"strconv"
	"sync"
	"syscall"
)

var profiles struct {
	sync.Mutex
	active   bool
	cpu      *os.File
	heap     *os.File
	allocs   *os.File
	block    *os.File
	mutex    *os.File
	trace    *os.File
	signal   chan os.Signal
	stopping chan struct{}
}

// StartProfiles starts the profiles selected for a compiled FLAG process.
func StartProfiles() {
	paths := struct {
		cpu, heap, allocs, block, mutex, trace, http string
	}{
		cpu:    os.Getenv("FLAG_CPU_PROFILE"),
		heap:   os.Getenv("FLAG_MEM_PROFILE"),
		allocs: os.Getenv("FLAG_ALLOC_PROFILE"),
		block:  os.Getenv("FLAG_BLOCK_PROFILE"),
		mutex:  os.Getenv("FLAG_MUTEX_PROFILE"),
		trace:  os.Getenv("FLAG_TRACE"),
		http:   os.Getenv("FLAG_PROFILE_HTTP"),
	}
	if paths.cpu == "" && paths.heap == "" && paths.allocs == "" &&
		paths.block == "" && paths.mutex == "" && paths.trace == "" && paths.http == "" {
		return
	}

	blockRate := 1
	var err error
	if paths.block != "" {
		blockRate, err = profileRate("FLAG_BLOCK_RATE", 1)
		if err != nil {
			panic(err)
		}
	}
	mutexFraction := 1
	if paths.mutex != "" {
		mutexFraction, err = profileRate("FLAG_MUTEX_FRACTION", 1)
		if err != nil {
			panic(err)
		}
	}

	profiles.Lock()
	defer profiles.Unlock()
	if profiles.active {
		return
	}

	create := func(path string) (*os.File, error) {
		if path == "" {
			return nil, nil
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create profile directory for %s: %w", path, err)
		}
		file, err := os.Create(path)
		if err != nil {
			return nil, fmt.Errorf("create profile %s: %w", path, err)
		}
		return file, nil
	}

	created := make([]*os.File, 0, 6)
	open := func(path string) *os.File {
		file, openErr := create(path)
		if openErr != nil {
			for _, started := range created {
				_ = started.Close()
			}
			profiles.cpu = nil
			profiles.heap = nil
			profiles.allocs = nil
			profiles.block = nil
			profiles.mutex = nil
			profiles.trace = nil
			panic(openErr)
		}
		if file != nil {
			created = append(created, file)
		}
		return file
	}

	profiles.cpu = open(paths.cpu)
	profiles.heap = open(paths.heap)
	profiles.allocs = open(paths.allocs)
	profiles.block = open(paths.block)
	profiles.mutex = open(paths.mutex)
	profiles.trace = open(paths.trace)

	cpuStarted := false
	traceStarted := false
	failStart := func(startErr error) {
		if traceStarted {
			trace.Stop()
		}
		if cpuStarted {
			pprof.StopCPUProfile()
		}
		for _, started := range created {
			_ = started.Close()
		}
		profiles.cpu = nil
		profiles.heap = nil
		profiles.allocs = nil
		profiles.block = nil
		profiles.mutex = nil
		profiles.trace = nil
		panic(fmt.Errorf("start profile: %w", startErr))
	}

	if profiles.cpu != nil {
		if err := pprof.StartCPUProfile(profiles.cpu); err != nil {
			failStart(err)
		}
		cpuStarted = true
	}
	if profiles.trace != nil {
		if err := trace.Start(profiles.trace); err != nil {
			failStart(err)
		}
		traceStarted = true
	}
	if profiles.block != nil {
		runtime.SetBlockProfileRate(blockRate)
	}
	if profiles.mutex != nil {
		runtime.SetMutexProfileFraction(mutexFraction)
	}

	httpStarted := startProfileHTTP(paths.http)
	anyFile := len(created) > 0
	if !anyFile && !httpStarted {
		return
	}

	profiles.active = true
	profiles.signal = make(chan os.Signal, 1)
	profiles.stopping = make(chan struct{})
	signal.Notify(profiles.signal, os.Interrupt, syscall.SIGTERM)
	go func(sig <-chan os.Signal, stopping <-chan struct{}) {
		select {
		case <-sig:
			if stopProfiles() {
				os.Exit(130)
			}
		case <-stopping:
		}
	}(profiles.signal, profiles.stopping)
}

func profileRate(name string, defaultValue int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return defaultValue, nil
	}
	rate, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s=%q: %w", name, value, err)
	}
	if rate < 0 {
		return 0, fmt.Errorf("parse %s=%q: rate must not be negative", name, value)
	}
	return rate, nil
}

// StopProfiles flushes and closes every profile started by StartProfiles.
func StopProfiles() {
	stopProfiles()
}

func stopProfiles() bool {
	profiles.Lock()
	if !profiles.active {
		profiles.Unlock()
		return false
	}
	profiles.active = false

	if profiles.signal != nil {
		signal.Stop(profiles.signal)
	}
	if profiles.stopping != nil {
		close(profiles.stopping)
	}

	if profiles.cpu != nil {
		pprof.StopCPUProfile()
	}
	if profiles.trace != nil {
		trace.Stop()
	}

	var stopErr error
	record := func(name string, file *os.File) {
		if stopErr == nil && file != nil {
			if err := pprof.Lookup(name).WriteTo(file, 0); err != nil {
				stopErr = fmt.Errorf("write %s profile: %w", name, err)
			}
		}
	}
	if profiles.heap != nil {
		runtime.GC()
		record("heap", profiles.heap)
	}
	record("allocs", profiles.allocs)
	record("block", profiles.block)
	record("mutex", profiles.mutex)

	for _, file := range []*os.File{
		profiles.cpu,
		profiles.heap,
		profiles.allocs,
		profiles.block,
		profiles.mutex,
		profiles.trace,
	} {
		if file != nil {
			if err := file.Close(); stopErr == nil && err != nil {
				stopErr = fmt.Errorf("close profile %s: %w", file.Name(), err)
			}
		}
	}
	profiles.cpu = nil
	profiles.heap = nil
	profiles.allocs = nil
	profiles.block = nil
	profiles.mutex = nil
	profiles.trace = nil
	profiles.signal = nil
	profiles.stopping = nil
	profiles.Unlock()

	if stopErr != nil {
		panic(stopErr)
	}
	return true
}
