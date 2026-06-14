package store

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestFileStore_SetGet(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	if err := fs.Set("user:123", []byte("alice")); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	val, err := fs.Get("user:123")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if string(val) != "alice" {
		t.Fatalf("Get value mismatch: got %q, want alice", string(val))
	}
}

func TestFileStore_Get_NotFound(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	_, err = fs.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestFileStore_Delete(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	fs.Set("key1", []byte("val1"))
	fs.Delete("key1")

	_, err = fs.Get("key1")
	if err == nil {
		t.Fatal("expected error after delete")
	}
}

func TestFileStore_Persistence(t *testing.T) {
	dir := t.TempDir()

	// Phase 1: create, write, close.
	fs1, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	fs1.Set("persist_key", []byte("persist_val"))
	fs1.Close()

	// Ensure file exists before reopen.
	files, _ := os.ReadDir(dir)
	if len(files) == 0 {
		t.Fatal("expected files to be written before close")
	}

	// Phase 2: reopen, read.
	fs2, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore reopen failed: %v", err)
	}
	defer fs2.Close()

	val, err := fs2.Get("persist_key")
	if err != nil {
		t.Fatalf("Get after reopen failed: %v", err)
	}
	if string(val) != "persist_val" {
		t.Fatalf("persisted value mismatch: got %q", string(val))
	}
}

func TestFileStore_ConcurrentReadWrite(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := "key"
			val := []byte("val")
			if err := fs.Set(key, val); err != nil {
				t.Errorf("Set failed: %v", err)
			}
			_, _ = fs.Get(key)
		}(i)
	}
	wg.Wait()
}

func TestFileStore_FilePerKey(t *testing.T) {
	dir := t.TempDir()
	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	fs.Set("key_a", []byte("val_a"))
	fs.Set("key_b", []byte("val_b"))
	fs.Close() // force flush

	// Two .dat files should exist.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	var datCount int
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".dat" {
			datCount++
		}
	}
	if datCount != 2 {
		t.Fatalf("expected 2 .dat files, got %d", datCount)
	}
}

func TestFileStore_LoadExisting(t *testing.T) {
	dir := t.TempDir()

	// Manually create a data file.
	key := "preload"
	value := []byte("preloaded_value")
	filename := filepath.Join(dir, encodeKey(key)+".dat")
	if err := os.WriteFile(filename, value, 0644); err != nil {
		t.Fatalf("manual write failed: %v", err)
	}

	fs, err := NewFileStore(dir)
	if err != nil {
		t.Fatalf("NewFileStore failed: %v", err)
	}
	defer fs.Close()

	got, err := fs.Get(key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if string(got) != string(value) {
		t.Fatalf("loaded value mismatch: got %q, want %q", string(got), string(value))
	}
}
