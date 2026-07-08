package rankstore

import (
	"testing"

	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
)

func TestFileStore_SaveAndLoad(t *testing.T) {
	tempDir := t.TempDir()

	s, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	rank := rankmodel.DBSaveRank{
		Period: 1,
		List: []rankmodel.RankItem{
			{ID: "user1", Score: 100, ScoreTime: 1.0, Timestamp: 1234567890},
		},
	}

	if err := s.Save("rank1", rank); err != nil {
		t.Fatal(err)
	}

	loaded, err := s.Load("rank1")
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Period != rank.Period {
		t.Errorf("Period mismatch: got %d, want %d", loaded.Period, rank.Period)
	}
	if len(loaded.List) != len(rank.List) {
		t.Errorf("List length mismatch: got %d, want %d", len(loaded.List), len(rank.List))
	}
	if len(loaded.List) > 0 && loaded.List[0].ID != rank.List[0].ID {
		t.Errorf("List[0].ID mismatch: got %s, want %s", loaded.List[0].ID, rank.List[0].ID)
	}
}

func TestFileStore_LoadAll(t *testing.T) {
	tempDir := t.TempDir()

	s, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	rank1 := rankmodel.DBSaveRank{Period: 1, List: []rankmodel.RankItem{{ID: "u1", Score: 100}}}
	rank2 := rankmodel.DBSaveRank{Period: 2, List: []rankmodel.RankItem{{ID: "u2", Score: 200}}}

	if err := s.Save("rank1", rank1); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("rank2", rank2); err != nil {
		t.Fatal(err)
	}

	all, err := s.LoadAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 2 {
		t.Fatalf("expected 2 ranks, got %d", len(all))
	}

	// Verify contents (order is sorted by RankID)
	if all[0].RankID != "rank1" {
		t.Errorf("expected first rankID to be rank1, got %s", all[0].RankID)
	}
	if all[1].RankID != "rank2" {
		t.Errorf("expected second rankID to be rank2, got %s", all[1].RankID)
	}
	if all[0].RankConfigID != "rank1" {
		t.Errorf("expected first RankConfigID to be rank1, got %s", all[0].RankConfigID)
	}
	if all[1].RankConfigID != "rank2" {
		t.Errorf("expected second RankConfigID to be rank2, got %s", all[1].RankConfigID)
	}
}

func TestFileStore_LoadNotFound(t *testing.T) {
	tempDir := t.TempDir()

	s, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	_, err = s.Load("nonexistent")
	if err == nil {
		t.Fatal("expected error for non-existent rank, got nil")
	}
}

func TestFileStore_LoadAllEmpty(t *testing.T) {
	tempDir := t.TempDir()

	s, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	all, err := s.LoadAll()
	if err != nil {
		t.Fatal(err)
	}

	if len(all) != 0 {
		t.Fatalf("expected 0 ranks, got %d", len(all))
	}
}

func TestFileStore_Persistence(t *testing.T) {
	tempDir := t.TempDir()

	s1, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	rank := rankmodel.DBSaveRank{Period: 42, List: []rankmodel.RankItem{{ID: "user1", Score: 999}}}
	if err := s1.Save("persist", rank); err != nil {
		t.Fatal(err)
	}

	// Close to flush async writes
	if err := s1.Close(); err != nil {
		t.Fatal(err)
	}

	// Create a new store on the same directory to simulate restart
	s2, err := NewFileStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := s2.Load("persist")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Period != 42 {
		t.Errorf("Period mismatch: got %d, want 42", loaded.Period)
	}
	if len(loaded.List) != 1 || loaded.List[0].Score != 999 {
		t.Errorf("List mismatch: got %+v", loaded.List)
	}

	// Verify LoadAll also works after restart
	all, err := s2.LoadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("expected 1 rank after restart, got %d", len(all))
	}
	if all[0].RankID != "persist" {
		t.Errorf("expected RankID persist, got %s", all[0].RankID)
	}
}
