package randomx

import (
	"sync"
)

// Hasher provides a simple high-level API for RandomX hashing
// It manages cache/dataset/VM lifecycle automatically
type Hasher struct {
	cache   *Cache
	dataset *Dataset
	vm      *VM
	flags   Flag
	seed    []byte
	fullMem bool
	mu      sync.Mutex
}

// HasherConfig configures the Hasher
type HasherConfig struct {
	// Seed is the key used to initialize RandomX (required)
	Seed []byte
	// FullMem enables full 2GB dataset mode (faster but uses more memory)
	FullMem bool
	// Workers is the number of threads for dataset initialization (0 = NumCPU)
	Workers uint32
	// Flags override auto-detected flags (0 = use recommended)
	Flags Flag
}

// NewHasher creates a new RandomX hasher with the given configuration
func NewHasher(cfg HasherConfig) (*Hasher, error) {
	flags := cfg.Flags
	if flags == 0 {
		flags = GetFlags()
	}

	if cfg.FullMem {
		flags |= FlagFullMem
	}

	cache, err := NewCache(flags, cfg.Seed)
	if err != nil {
		return nil, err
	}

	h := &Hasher{
		cache:   cache,
		flags:   flags,
		seed:    cfg.Seed,
		fullMem: cfg.FullMem,
	}

	if cfg.FullMem {
		dataset, err := NewDataset(flags, cache, cfg.Workers)
		if err != nil {
			cache.Close()
			return nil, err
		}
		h.dataset = dataset

		vm, err := NewVM(flags, nil, dataset)
		if err != nil {
			dataset.Close()
			cache.Close()
			return nil, err
		}
		h.vm = vm
	} else {
		vm, err := NewVM(flags, cache, nil)
		if err != nil {
			cache.Close()
			return nil, err
		}
		h.vm = vm
	}

	return h, nil
}

// Hash computes the RandomX hash of the input data
func (h *Hasher) Hash(data []byte) ([32]byte, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	var result [32]byte

	hash, err := h.vm.Hash(data)
	if err != nil {
		return result, err
	}

	copy(result[:], hash)
	return result, nil
}

// Close releases all resources
func (h *Hasher) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.vm != nil {
		h.vm.Close()
		h.vm = nil
	}
	if h.dataset != nil {
		h.dataset.Close()
		h.dataset = nil
	}
	if h.cache != nil {
		h.cache.Close()
		h.cache = nil
	}
}

// IsFullMem returns true if using full 2GB dataset mode
func (h *Hasher) IsFullMem() bool {
	return h.fullMem
}

// GetFlags returns the flags used by this hasher
func (h *Hasher) GetFlags() Flag {
	return h.flags
}
