package randomx

/*
#cgo CFLAGS: -I${SRCDIR}/deps/RandomX/src
#cgo LDFLAGS: -L${SRCDIR}/deps/RandomX/build -lrandomx -lstdc++ -lm -lpthread

#include <randomx.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"sync"
	"unsafe"
)

// Flag represents RandomX configuration flags
type Flag uint32

const (
	// FlagDefault is for shared/web hosting environments
	FlagDefault Flag = 0
	// FlagLargePages enables large memory pages (requires admin/root)
	FlagLargePages Flag = 1
	// FlagHardAES enables hardware AES instructions
	FlagHardAES Flag = 2
	// FlagFullMem uses full 2GB dataset instead of 256MB cache
	FlagFullMem Flag = 4
	// FlagJIT enables JIT compilation
	FlagJIT Flag = 8
	// FlagSecure prevents JIT memory from being writable and executable at the same time
	FlagSecure Flag = 16
	// FlagArgon2SSSE3 uses SSSE3 for Argon2
	FlagArgon2SSSE3 Flag = 32
	// FlagArgon2AVX2 uses AVX2 for Argon2
	FlagArgon2AVX2 Flag = 64
	// FlagArgon2 uses optimized Argon2 (SSSE3 + AVX2)
	FlagArgon2 Flag = FlagArgon2SSSE3 | FlagArgon2AVX2
)

// GetFlags returns recommended flags for this CPU
func GetFlags() Flag {
	return Flag(C.randomx_get_flags())
}

func (f Flag) toC() C.randomx_flags {
	return C.randomx_flags(f)
}

var (
	ErrCacheAlloc   = errors.New("failed to allocate RandomX cache")
	ErrCacheInit    = errors.New("failed to initialize RandomX cache")
	ErrDatasetAlloc = errors.New("failed to allocate RandomX dataset")
	ErrVMCreate     = errors.New("failed to create RandomX VM")
	ErrNilVM        = errors.New("VM is nil")
	ErrNilCache     = errors.New("cache is nil")
)

// Cache holds RandomX cache (256MB, used in light mode)
type Cache struct {
	ptr  *C.randomx_cache
	mu   sync.Mutex
	seed []byte
}

// Dataset holds RandomX dataset (2GB, used in full mode)
type Dataset struct {
	ptr   *C.randomx_dataset
	cache *Cache
}

// VM is the RandomX virtual machine
type VM struct {
	ptr     *C.randomx_vm
	cache   *Cache
	dataset *Dataset
	mu      sync.Mutex
}

// NewCache creates and initializes a new RandomX cache with the given seed
func NewCache(flags Flag, seed []byte) (*Cache, error) {
	cFlags := flags.toC()

	ptr := C.randomx_alloc_cache(cFlags)
	if ptr == nil {
		return nil, ErrCacheAlloc
	}

	cache := &Cache{
		ptr:  ptr,
		seed: make([]byte, len(seed)),
	}
	copy(cache.seed, seed)

	// Initialize cache with seed
	seedPtr := unsafe.Pointer(&seed[0])
	C.randomx_init_cache(ptr, seedPtr, C.size_t(len(seed)))

	runtime.SetFinalizer(cache, func(c *Cache) {
		c.Close()
	})

	return cache, nil
}

// Close releases the cache resources
func (c *Cache) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.ptr != nil {
		C.randomx_release_cache(c.ptr)
		c.ptr = nil
	}
}

// NewDataset creates and initializes a new RandomX dataset (2GB)
// workerNum specifies number of threads to use for initialization
func NewDataset(flags Flag, cache *Cache, workerNum uint32) (*Dataset, error) {
	if cache == nil || cache.ptr == nil {
		return nil, ErrNilCache
	}

	cFlags := flags.toC()

	ptr := C.randomx_alloc_dataset(cFlags)
	if ptr == nil {
		return nil, ErrDatasetAlloc
	}

	dataset := &Dataset{
		ptr:   ptr,
		cache: cache,
	}

	// Initialize dataset using multiple goroutines
	itemCount := uint32(C.randomx_dataset_item_count())

	if workerNum == 0 {
		workerNum = uint32(runtime.NumCPU())
	}

	var wg sync.WaitGroup
	itemsPerWorker := itemCount / workerNum

	for i := uint32(0); i < workerNum; i++ {
		wg.Add(1)
		startItem := i * itemsPerWorker
		count := itemsPerWorker
		if i == workerNum-1 {
			count = itemCount - startItem // Last worker handles remainder
		}

		go func(start, cnt uint32) {
			defer wg.Done()
			C.randomx_init_dataset(ptr, cache.ptr, C.ulong(start), C.ulong(cnt))
		}(startItem, count)
	}

	wg.Wait()

	runtime.SetFinalizer(dataset, func(d *Dataset) {
		d.Close()
	})

	return dataset, nil
}

// Close releases the dataset resources
func (d *Dataset) Close() {
	if d.ptr != nil {
		C.randomx_release_dataset(d.ptr)
		d.ptr = nil
	}
}

// NewVM creates a new RandomX virtual machine
// For light mode: pass cache, nil for dataset
// For full mode: pass nil for cache, dataset (dataset contains cache reference)
func NewVM(flags Flag, cache *Cache, dataset *Dataset) (*VM, error) {
	cFlags := flags.toC()

	var cachePtr *C.randomx_cache
	var datasetPtr *C.randomx_dataset

	if cache != nil {
		cachePtr = cache.ptr
	}
	if dataset != nil {
		datasetPtr = dataset.ptr
	}

	ptr := C.randomx_create_vm(cFlags, cachePtr, datasetPtr)
	if ptr == nil {
		return nil, ErrVMCreate
	}

	vm := &VM{
		ptr:     ptr,
		cache:   cache,
		dataset: dataset,
	}

	runtime.SetFinalizer(vm, func(v *VM) {
		v.Close()
	})

	return vm, nil
}

// Hash calculates the RandomX hash of the input
func (vm *VM) Hash(input []byte) ([]byte, error) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr == nil {
		return nil, ErrNilVM
	}

	output := make([]byte, 32)

	var inputPtr unsafe.Pointer
	if len(input) > 0 {
		inputPtr = unsafe.Pointer(&input[0])
	}

	C.randomx_calculate_hash(
		vm.ptr,
		inputPtr,
		C.size_t(len(input)),
		unsafe.Pointer(&output[0]),
	)

	return output, nil
}

// HashFirst begins a hash sequence (for batch hashing)
func (vm *VM) HashFirst(input []byte) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr == nil {
		return
	}

	var inputPtr unsafe.Pointer
	if len(input) > 0 {
		inputPtr = unsafe.Pointer(&input[0])
	}

	C.randomx_calculate_hash_first(vm.ptr, inputPtr, C.size_t(len(input)))
}

// HashNext continues hash sequence, returns previous hash and queues next input
func (vm *VM) HashNext(input []byte) []byte {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr == nil {
		return nil
	}

	output := make([]byte, 32)

	var inputPtr unsafe.Pointer
	if len(input) > 0 {
		inputPtr = unsafe.Pointer(&input[0])
	}

	C.randomx_calculate_hash_next(
		vm.ptr,
		inputPtr,
		C.size_t(len(input)),
		unsafe.Pointer(&output[0]),
	)

	return output
}

// HashLast finishes the hash sequence and returns the final hash
func (vm *VM) HashLast() []byte {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr == nil {
		return nil
	}

	output := make([]byte, 32)
	C.randomx_calculate_hash_last(vm.ptr, unsafe.Pointer(&output[0]))
	return output
}

// Close releases the VM resources
func (vm *VM) Close() {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr != nil {
		C.randomx_destroy_vm(vm.ptr)
		vm.ptr = nil
	}
}

// SetCache updates the VM's cache (for light mode)
func (vm *VM) SetCache(cache *Cache) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr != nil && cache != nil && cache.ptr != nil {
		C.randomx_vm_set_cache(vm.ptr, cache.ptr)
		vm.cache = cache
	}
}

// SetDataset updates the VM's dataset (for full mode)
func (vm *VM) SetDataset(dataset *Dataset) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	if vm.ptr != nil && dataset != nil && dataset.ptr != nil {
		C.randomx_vm_set_dataset(vm.ptr, dataset.ptr)
		vm.dataset = dataset
	}
}
