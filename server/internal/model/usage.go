package model

import "sync"

type FuncUsage struct {
	RSS     int
	JSONRSS int
	Atom    int
}

var funcUsage = struct {
	mu    sync.Mutex
	value FuncUsage
}{}

func RecordRSSUsage() {

	funcUsage.mu.Lock()
	defer funcUsage.mu.Unlock()

	funcUsage.value.RSS++
}

func RecordJSONRSSUsage() {

	funcUsage.mu.Lock()
	defer funcUsage.mu.Unlock()

	funcUsage.value.JSONRSS++
}

func RecordAtomUsage() {

	funcUsage.mu.Lock()
	defer funcUsage.mu.Unlock()

	funcUsage.value.Atom++
}

func TakeFuncUsage() FuncUsage {

	funcUsage.mu.Lock()
	defer funcUsage.mu.Unlock()

	usage := funcUsage.value

	funcUsage.value = FuncUsage{}

	return usage
}

func ResetFuncUsage() {

	funcUsage.mu.Lock()
	defer funcUsage.mu.Unlock()

	funcUsage.value = FuncUsage{}
}
