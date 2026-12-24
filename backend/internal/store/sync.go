package store

import (
	"context"
	"sort"
	"time"

	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
)

func (s *Store) RegisterDevice(_ context.Context, websiteID, userID, name, platform, clientDeviceID string) (domain.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for i, device := range s.devices {
		if device.WebsiteID == websiteID && device.ClientDeviceID == clientDeviceID {
			s.devices[i].Name = name
			s.devices[i].Platform = platform
			s.devices[i].UserID = userID
			s.devices[i].LastSeenAt = now
			return s.devices[i], nil
		}
	}
	device := domain.Device{
		ID: s.nextID("dev"), WebsiteID: websiteID, UserID: userID,
		Name: name, Platform: platform, ClientDeviceID: clientDeviceID,
		LastSeenAt: now, CreatedAt: now,
	}
	s.devices = append(s.devices, device)
	return device, nil
}

func (s *Store) Devices(_ context.Context, websiteID string) ([]domain.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.Device{}
	for _, device := range s.devices {
		if device.WebsiteID == websiteID {
			out = append(out, device)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) DeviceByID(_ context.Context, websiteID, deviceID string) (domain.Device, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, device := range s.devices {
		if device.ID == deviceID && device.WebsiteID == websiteID {
			return device, nil
		}
	}
	return domain.Device{}, repository.ErrNotFound
}

func (s *Store) RevokeDevice(_ context.Context, websiteID, deviceID string) (domain.Device, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, device := range s.devices {
		if device.ID == deviceID && device.WebsiteID == websiteID && device.RevokedAt == nil {
			now := time.Now().UTC()
			s.devices[i].RevokedAt = &now
			return s.devices[i], nil
		}
	}
	return domain.Device{}, repository.ErrNotFound
}

func (s *Store) TouchDevice(_ context.Context, deviceID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, device := range s.devices {
		if device.ID == deviceID {
			s.devices[i].LastSeenAt = time.Now().UTC()
			return nil
		}
	}
	return repository.ErrNotFound
}

func (s *Store) SyncOperationByClientID(_ context.Context, websiteID, clientOperationID string) (domain.SyncOperation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, operation := range s.syncOperations {
		if operation.WebsiteID == websiteID && operation.ClientOperationID == clientOperationID {
			return operation, nil
		}
	}
	return domain.SyncOperation{}, repository.ErrNotFound
}

func (s *Store) SyncOperationByID(_ context.Context, websiteID, operationID string) (domain.SyncOperation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, operation := range s.syncOperations {
		if operation.ID == operationID && operation.WebsiteID == websiteID {
			return operation, nil
		}
	}
	return domain.SyncOperation{}, repository.ErrNotFound
}

func (s *Store) SaveSyncOperation(_ context.Context, operation domain.SyncOperation) (domain.SyncOperation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.syncOperations {
		if existing.WebsiteID == operation.WebsiteID && existing.ClientOperationID == operation.ClientOperationID {
			return domain.SyncOperation{}, repository.ErrConflict
		}
	}
	now := time.Now().UTC()
	operation.ID = s.nextID("syn")
	operation.CreatedAt = now
	operation.UpdatedAt = now
	s.syncOperations = append(s.syncOperations, operation)
	return operation, nil
}

func (s *Store) UpdateSyncOperation(_ context.Context, operationID, status, reason, resultID string) (domain.SyncOperation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, operation := range s.syncOperations {
		if operation.ID == operationID {
			s.syncOperations[i].Status = status
			s.syncOperations[i].Reason = reason
			s.syncOperations[i].ResultID = resultID
			s.syncOperations[i].UpdatedAt = time.Now().UTC()
			return s.syncOperations[i], nil
		}
	}
	return domain.SyncOperation{}, repository.ErrNotFound
}

func (s *Store) SyncOperations(_ context.Context, websiteID string, limit, offset int) ([]domain.SyncOperation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []domain.SyncOperation{}
	for _, operation := range s.syncOperations {
		if operation.WebsiteID == websiteID {
			out = append(out, operation)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	items, _ := page(out, limit, offset)
	return items, nil
}
