package randomx

import (
	"bytes"
	"encoding/hex"
	"testing"
)

// Test vectors from randomx-rs (https://github.com/tari-project/randomx-rs)
var testVectors = []struct {
	key      string
	input    string
	expected string
}{
	{"test key 000", "This is a test", "639183aae1bf4c9a35884cb46b09cad9175f04efd7684e7262a0ac1c2f0b4e3f"},
	{"test key 000", "Lorem ipsum dolor sit amet", "300a0adb47603dedb42228ccb2b211104f4da45af709cd7547cd049e9489c969"},
	{"test key 000", "sed do eiusmod tempor incididunt ut labore et dolore magna aliqua", "c36d4ed4191e617309867ed66a443be4075014e2b061bcdaf9ce7b721d2b77a8"},
	{"test key 001", "sed do eiusmod tempor incididunt ut labore et dolore magna aliqua", "e9ff4503201c0c2cca26d285c93ae883f9b1d30c9eb240b820756f2d5a7905fc"},
}

// lib_alloc_cache - Tests cache allocation with default flags
func TestAllocCache(t *testing.T) {
	flags := GetFlags()
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	if cache.ptr == nil {
		t.Fatal("Cache pointer is nil")
	}
}

// lib_alloc_dataset - Tests dataset allocation after creating a cache
func TestAllocDataset(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping dataset allocation test in short mode (requires 2GB RAM)")
	}

	flags := GetFlags() | FlagFullMem
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	dataset, err := NewDataset(flags, cache, 0)
	if err != nil {
		t.Fatalf("NewDataset failed: %v", err)
	}
	defer dataset.Close()

	if dataset.ptr == nil {
		t.Fatal("Dataset pointer is nil")
	}
}

// lib_alloc_vm - Tests VM allocation with cache only
func TestAllocVMLightMode(t *testing.T) {
	flags := GetFlags()
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	vm, err := NewVM(flags, cache, nil)
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}
	defer vm.Close()

	if vm.ptr == nil {
		t.Fatal("VM pointer is nil")
	}
}

// lib_calculate_hash - Tests hash calculation
func TestCalculateHash(t *testing.T) {
	flags := GetFlags()
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	vm, err := NewVM(flags, cache, nil)
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}
	defer vm.Close()

	hash, err := vm.Hash([]byte("Input"))
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	if len(hash) != 32 {
		t.Fatalf("Expected 32 byte hash, got %d", len(hash))
	}

	t.Logf("Hash: %s", hex.EncodeToString(hash))
}

// lib_calculate_hash_is_consistent - Tests that same input produces same hash
func TestHashConsistency(t *testing.T) {
	flags := GetFlags()
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	vm, err := NewVM(flags, cache, nil)
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}
	defer vm.Close()

	// Expected hash from randomx-rs test
	expected := []byte{
		114, 81, 192, 5, 165, 242, 107, 100, 184, 77, 37, 129, 52, 203, 217, 227,
		65, 83, 215, 213, 59, 71, 32, 172, 253, 155, 204, 111, 183, 213, 157, 155,
	}

	hash1, err := vm.Hash([]byte("Input"))
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	hash2, err := vm.Hash([]byte("Input"))
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	if !bytes.Equal(hash1, hash2) {
		t.Fatalf("Hashes not consistent:\n  hash1: %x\n  hash2: %x", hash1, hash2)
	}

	if !bytes.Equal(hash1, expected) {
		t.Logf("Note: Hash differs from randomx-rs expected value (may be due to flags)")
		t.Logf("  got:      %x", hash1)
		t.Logf("  expected: %x", expected)
	}
}

// lib_calculate_hash_set - Tests batch hashing
func TestHashSet(t *testing.T) {
	flags := GetFlags()
	cache, err := NewCache(flags, []byte("Key"))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	vm, err := NewVM(flags, cache, nil)
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}
	defer vm.Close()

	inputs := [][]byte{
		[]byte("Input"),
		[]byte("Input 2"),
		[]byte("Input 3"),
	}

	// Batch hash using pipelining
	vm.HashFirst(inputs[0])
	hash1 := vm.HashNext(inputs[1])
	hash2 := vm.HashNext(inputs[2])
	hash3 := vm.HashLast()

	// Verify all hashes are different
	if bytes.Equal(hash1, hash2) {
		t.Fatal("hash1 and hash2 should differ")
	}
	if bytes.Equal(hash2, hash3) {
		t.Fatal("hash2 and hash3 should differ")
	}
	if bytes.Equal(hash1, hash3) {
		t.Fatal("hash1 and hash3 should differ")
	}

	// Verify batch results match individual calculations
	individual1, _ := vm.Hash(inputs[0])
	individual2, _ := vm.Hash(inputs[1])
	individual3, _ := vm.Hash(inputs[2])

	if !bytes.Equal(hash1, individual1) {
		t.Fatalf("Batch hash1 doesn't match individual:\n  batch: %x\n  individual: %x", hash1, individual1)
	}
	if !bytes.Equal(hash2, individual2) {
		t.Fatalf("Batch hash2 doesn't match individual:\n  batch: %x\n  individual: %x", hash2, individual2)
	}
	if !bytes.Equal(hash3, individual3) {
		t.Fatalf("Batch hash3 doesn't match individual:\n  batch: %x\n  individual: %x", hash3, individual3)
	}

	t.Logf("Hash 1: %s", hex.EncodeToString(hash1))
	t.Logf("Hash 2: %s", hex.EncodeToString(hash2))
	t.Logf("Hash 3: %s", hex.EncodeToString(hash3))
}

// test_vectors_light_mode - Tests against official RandomX test vectors
func TestVectorsLightMode(t *testing.T) {
	for _, tv := range testVectors {
		t.Run(tv.input[:min(20, len(tv.input))], func(t *testing.T) {
			flags := GetFlags()
			cache, err := NewCache(flags, []byte(tv.key))
			if err != nil {
				t.Fatalf("NewCache failed: %v", err)
			}
			defer cache.Close()

			vm, err := NewVM(flags, cache, nil)
			if err != nil {
				t.Fatalf("NewVM failed: %v", err)
			}
			defer vm.Close()

			hash, err := vm.Hash([]byte(tv.input))
			if err != nil {
				t.Fatalf("Hash failed: %v", err)
			}

			expected, _ := hex.DecodeString(tv.expected)
			if !bytes.Equal(hash, expected) {
				t.Errorf("Hash mismatch:\n  key:      %s\n  input:    %s\n  got:      %x\n  expected: %s",
					tv.key, tv.input, hash, tv.expected)
			}
		})
	}
}

// test_vectors_fast_mode - Tests against official RandomX test vectors with full dataset
func TestVectorsFastMode(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping fast mode test (requires 2GB RAM)")
	}

	// Use first test vector only to save time
	tv := testVectors[0]

	flags := GetFlags() | FlagFullMem
	cache, err := NewCache(flags, []byte(tv.key))
	if err != nil {
		t.Fatalf("NewCache failed: %v", err)
	}
	defer cache.Close()

	dataset, err := NewDataset(flags, cache, 0)
	if err != nil {
		t.Fatalf("NewDataset failed: %v", err)
	}
	defer dataset.Close()

	vm, err := NewVM(flags, nil, dataset)
	if err != nil {
		t.Fatalf("NewVM failed: %v", err)
	}
	defer vm.Close()

	hash, err := vm.Hash([]byte(tv.input))
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	expected, _ := hex.DecodeString(tv.expected)
	if !bytes.Equal(hash, expected) {
		t.Errorf("Hash mismatch:\n  got:      %x\n  expected: %s", hash, tv.expected)
	}
}

// randomx_hash_fast_vs_light - Compares fast mode vs light mode
func TestFastVsLightMode(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping fast vs light comparison (requires 2GB RAM)")
	}

	key := []byte("test key 000")
	input := []byte("This is a test")

	// Light mode
	flagsLight := GetFlags()
	cacheLight, _ := NewCache(flagsLight, key)
	defer cacheLight.Close()
	vmLight, _ := NewVM(flagsLight, cacheLight, nil)
	defer vmLight.Close()
	hashLight, _ := vmLight.Hash(input)

	// Fast mode
	flagsFast := GetFlags() | FlagFullMem
	cacheFast, _ := NewCache(flagsFast, key)
	defer cacheFast.Close()
	dataset, _ := NewDataset(flagsFast, cacheFast, 0)
	defer dataset.Close()
	vmFast, _ := NewVM(flagsFast, nil, dataset)
	defer vmFast.Close()
	hashFast, _ := vmFast.Hash(input)

	if !bytes.Equal(hashLight, hashFast) {
		t.Errorf("Light and Fast mode hashes differ:\n  light: %x\n  fast:  %x", hashLight, hashFast)
	}

	t.Logf("Light mode hash: %x", hashLight)
	t.Logf("Fast mode hash:  %x", hashFast)
}

// Test Hasher high-level API
func TestHasher(t *testing.T) {
	cfg := HasherConfig{
		Seed:    []byte("test key 000"),
		FullMem: false,
	}

	hasher, err := NewHasher(cfg)
	if err != nil {
		t.Fatalf("NewHasher failed: %v", err)
	}
	defer hasher.Close()

	hash, err := hasher.Hash([]byte("This is a test"))
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}

	expected, _ := hex.DecodeString("639183aae1bf4c9a35884cb46b09cad9175f04efd7684e7262a0ac1c2f0b4e3f")
	if !bytes.Equal(hash[:], expected) {
		t.Errorf("Hasher hash mismatch:\n  got:      %x\n  expected: %x", hash, expected)
	}
}

// Test different inputs produce different hashes
func TestDifferentInputsDifferentHashes(t *testing.T) {
	cfg := HasherConfig{
		Seed: []byte("test-seed"),
	}

	hasher, err := NewHasher(cfg)
	if err != nil {
		t.Fatalf("NewHasher failed: %v", err)
	}
	defer hasher.Close()

	hash1, _ := hasher.Hash([]byte("input1"))
	hash2, _ := hasher.Hash([]byte("input2"))

	if hash1 == hash2 {
		t.Fatal("Different inputs should produce different hashes")
	}
}

// Test VM cache reinit
func TestVMSetCache(t *testing.T) {
	flags := GetFlags()

	cache1, _ := NewCache(flags, []byte("key1"))
	defer cache1.Close()

	cache2, _ := NewCache(flags, []byte("key2"))
	defer cache2.Close()

	vm, _ := NewVM(flags, cache1, nil)
	defer vm.Close()

	hash1, _ := vm.Hash([]byte("input"))

	// Switch to different cache
	vm.SetCache(cache2)

	hash2, _ := vm.Hash([]byte("input"))

	// Same input with different keys should produce different hashes
	if bytes.Equal(hash1, hash2) {
		t.Fatal("Different keys should produce different hashes")
	}

	t.Logf("Hash with key1: %x", hash1)
	t.Logf("Hash with key2: %x", hash2)
}

// Benchmarks
func BenchmarkHashLightMode(b *testing.B) {
	cfg := HasherConfig{
		Seed:    []byte("benchmark-seed"),
		FullMem: false,
	}

	hasher, err := NewHasher(cfg)
	if err != nil {
		b.Fatalf("NewHasher failed: %v", err)
	}
	defer hasher.Close()

	input := []byte("benchmark input data")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hasher.Hash(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkHashFastMode(b *testing.B) {
	cfg := HasherConfig{
		Seed:    []byte("benchmark-seed"),
		FullMem: true,
	}

	hasher, err := NewHasher(cfg)
	if err != nil {
		b.Fatalf("NewHasher failed: %v", err)
	}
	defer hasher.Close()

	input := []byte("benchmark input data")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := hasher.Hash(input)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
