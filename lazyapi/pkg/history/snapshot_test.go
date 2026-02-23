package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

func TestSnapshotManager(t *testing.T) {
	// Create temp directory for testing
	tmpDir, err := os.MkdirTemp("", "lazyapi-test-*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	manager := NewManager(tmpDir)

	// Test GetHistoryDir
	expectedHistoryDir := filepath.Join(tmpDir, ".history")
	if manager.GetHistoryDir() != expectedHistoryDir {
		t.Errorf("GetHistoryDir() = %s, want %s", manager.GetHistoryDir(), expectedHistoryDir)
	}

	// Create a test collection
	collection := &collections.Collection{
		Info: collections.CollectionInfo{
			Name:        "Test Collection",
			Description: "A test collection",
			Schema:      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		Items: []collections.Item{
			{
				Name: "Test Request",
				Request: &collections.Request{
					Method: "GET",
					URL: &collections.URL{
						Raw: "https://api.example.com/test",
					},
				},
			},
		},
	}

	// Test SaveSnapshot
	err = manager.SaveSnapshot(collection)
	if err != nil {
		t.Fatalf("SaveSnapshot failed: %v", err)
	}

	// Wait to ensure different timestamp (format is in seconds)
	time.Sleep(1100 * time.Millisecond)

	// Save another snapshot
	collection.Items[0].Name = "Modified Request"
	err = manager.SaveSnapshot(collection)
	if err != nil {
		t.Fatalf("SaveSnapshot (2nd) failed: %v", err)
	}

	// Test ListSnapshots
	snapshots := manager.ListSnapshots("Test Collection")
	if len(snapshots) != 2 {
		t.Errorf("ListSnapshots() returned %d snapshots, want 2", len(snapshots))
	}

	// Verify snapshots are sorted newest first
	if len(snapshots) == 2 && snapshots[0].Timestamp.Before(snapshots[1].Timestamp) {
		t.Error("Snapshots not sorted correctly (newest first)")
	}

	// Test RestoreSnapshot
	if len(snapshots) > 0 {
		restored, err := manager.RestoreSnapshot(snapshots[0].Path)
		if err != nil {
			t.Fatalf("RestoreSnapshot failed: %v", err)
		}

		if restored.Info.Name != "Test Collection" {
			t.Errorf("Restored collection name = %s, want 'Test Collection'", restored.Info.Name)
		}

		if len(restored.Items) != 1 {
			t.Errorf("Restored collection has %d items, want 1", len(restored.Items))
		}
	}

	// Test ListSnapshots for non-existent collection
	emptySnapshots := manager.ListSnapshots("Non Existent Collection")
	if len(emptySnapshots) != 0 {
		t.Errorf("ListSnapshots for non-existent collection returned %d, want 0", len(emptySnapshots))
	}

	// Test SaveSnapshot with nil collection
	err = manager.SaveSnapshot(nil)
	if err != nil {
		t.Errorf("SaveSnapshot(nil) should not return error, got: %v", err)
	}
}

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Test Collection", "Test_Collection"},
		{"my-api_v2", "my-api_v2"},
		{"special!@#$chars", "specialchars"},
		{"", "collection"},
		{"123 Numbers", "123_Numbers"},
	}

	for _, tt := range tests {
		result := sanitizeName(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeName(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
