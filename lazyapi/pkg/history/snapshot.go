package history

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lazyapi/lazyapi/pkg/collections"
)

// Snapshot represents a saved version of a collection
type Snapshot struct {
	Path      string
	Timestamp time.Time
	Name      string
}

// Manager handles collection version history
type Manager struct {
	historyDir string
}

// NewManager creates a new history manager
func NewManager(configDir string) *Manager {
	historyDir := filepath.Join(configDir, ".history")
	os.MkdirAll(historyDir, 0755)
	return &Manager{
		historyDir: historyDir,
	}
}

// SaveSnapshot saves a snapshot of the collection before saving changes
func (self *Manager) SaveSnapshot(collection *collections.Collection) error {
	if collection == nil {
		return nil
	}

	// Create directory for this collection's history
	collectionName := sanitizeName(collection.Info.Name)
	snapshotDir := filepath.Join(self.historyDir, collectionName)
	if err := os.MkdirAll(snapshotDir, 0755); err != nil {
		return err
	}

	// Generate timestamp-based filename
	timestamp := time.Now().Format("2006-01-02_150405")
	filename := collectionName + "_" + timestamp + ".json"
	snapshotPath := filepath.Join(snapshotDir, filename)

	// Marshal collection to JSON
	data, err := json.MarshalIndent(collection, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(snapshotPath, data, 0644)
}

// ListSnapshots returns all snapshots for a collection, sorted by newest first
func (self *Manager) ListSnapshots(collectionName string) []Snapshot {
	collectionName = sanitizeName(collectionName)
	snapshotDir := filepath.Join(self.historyDir, collectionName)

	entries, err := os.ReadDir(snapshotDir)
	if err != nil {
		return nil
	}

	var snapshots []Snapshot
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		// Parse timestamp from filename (name_2006-01-02_150405.json)
		name := strings.TrimSuffix(entry.Name(), ".json")
		parts := strings.Split(name, "_")
		var timestamp time.Time
		if len(parts) >= 3 {
			dateStr := parts[len(parts)-2] + "_" + parts[len(parts)-1]
			timestamp, _ = time.Parse("2006-01-02_150405", dateStr)
		}
		if timestamp.IsZero() {
			timestamp = info.ModTime()
		}

		snapshots = append(snapshots, Snapshot{
			Path:      filepath.Join(snapshotDir, entry.Name()),
			Timestamp: timestamp,
			Name:      entry.Name(),
		})
	}

	// Sort by timestamp, newest first
	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].Timestamp.After(snapshots[j].Timestamp)
	})

	return snapshots
}

// RestoreSnapshot loads a collection from a snapshot file
func (self *Manager) RestoreSnapshot(snapshotPath string) (*collections.Collection, error) {
	data, err := os.ReadFile(snapshotPath)
	if err != nil {
		return nil, err
	}

	var collection collections.Collection
	if err := json.Unmarshal(data, &collection); err != nil {
		return nil, err
	}

	return &collection, nil
}

// GetHistoryDir returns the history directory path
func (self *Manager) GetHistoryDir() string {
	return self.historyDir
}

// sanitizeName creates a safe directory name
func sanitizeName(name string) string {
	result := ""
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			result += string(r)
		} else if r == ' ' {
			result += "_"
		}
	}
	if result == "" {
		result = "collection"
	}
	return result
}
