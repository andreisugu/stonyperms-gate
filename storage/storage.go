package storage

import (
	"github.com/google/uuid"

	"github.com/andreisugu/stonyperms-gate/model"
)

// DataBundle holds all loaded permissions data in memory.
type DataBundle struct {
	Users  map[uuid.UUID]*model.User
	Groups map[string]*model.Group
	Tracks map[string]*model.Track
	Logs   []model.LogEntry
}

// StorageChanges is a staged set of entity mutations that can be persisted in
// one batch. Providers that support transactions persist the entire set
// atomically so a mid-operation failure never leaves torn partial state.
type StorageChanges struct {
	SaveUsers    []*model.User
	DeleteUsers  []uuid.UUID
	SaveGroups   []*model.Group
	DeleteGroups []string
	SaveTracks   []*model.Track
	DeleteTracks []string
}

// BatchStorage is implemented by storage providers that can persist a set of
// entity mutations atomically (for example inside one SQL transaction).
type BatchStorage interface {
	ApplyChanges(changes StorageChanges) error
}

// ApplyChanges persists a staged mutation set. Providers implementing
// BatchStorage run it atomically; all other providers fall back to sequential
// per-entity calls in a deterministic order.
func ApplyChanges(store StorageProvider, changes StorageChanges) error {
	if store == nil {
		return nil
	}
	if batch, ok := store.(BatchStorage); ok {
		return batch.ApplyChanges(changes)
	}
	for _, g := range changes.SaveGroups {
		if err := store.SaveGroup(g); err != nil {
			return err
		}
	}
	for _, t := range changes.SaveTracks {
		if err := store.SaveTrack(t); err != nil {
			return err
		}
	}
	for _, u := range changes.SaveUsers {
		if err := store.SaveUser(u); err != nil {
			return err
		}
	}
	for _, id := range changes.DeleteUsers {
		if err := store.DeleteUser(id); err != nil {
			return err
		}
	}
	for _, name := range changes.DeleteTracks {
		if err := store.DeleteTrack(name); err != nil {
			return err
		}
	}
	for _, name := range changes.DeleteGroups {
		if err := store.DeleteGroup(name); err != nil {
			return err
		}
	}
	return nil
}

// StorageProvider abstracts the persistence layer for StonyPerms.
type StorageProvider interface {
	// LoadAll loads all users, groups, tracks, and logs from persistent storage.
	LoadAll() (*DataBundle, error)

	// SaveUser saves or updates a single user record.
	SaveUser(user *model.User) error

	// DeleteUser removes a user record by UUID.
	DeleteUser(id uuid.UUID) error

	// SaveGroup saves or updates a single group record.
	SaveGroup(group *model.Group) error

	// DeleteGroup removes a group record by name.
	DeleteGroup(name string) error

	// SaveTrack saves or updates a single track record.
	SaveTrack(track *model.Track) error

	// DeleteTrack removes a track record by name.
	DeleteTrack(name string) error

	// AppendLog appends an audit action log entry.
	AppendLog(entry model.LogEntry) error

	// GetLogs returns the most recent audit log entries up to limit.
	GetLogs(limit int) ([]model.LogEntry, error)
}
