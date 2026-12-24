package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/efzynx/MyPOS/backend/internal/db"
	"github.com/efzynx/MyPOS/backend/internal/domain"
	"github.com/efzynx/MyPOS/backend/internal/repository"
	"github.com/jackc/pgx/v5"
)

func device(row db.Device) domain.Device {
	value := domain.Device{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		UserID: uuidString(row.UserID), Name: row.Name, Platform: row.Platform,
		ClientDeviceID: row.ClientDeviceID,
		LastSeenAt:     row.LastSeenAt.Time, CreatedAt: row.CreatedAt.Time,
	}
	if row.RevokedAt.Valid {
		revoked := row.RevokedAt.Time
		value.RevokedAt = &revoked
	}
	return value
}

func (r *Repository) RegisterDevice(ctx context.Context, websiteID, userID, name, platform, clientDeviceID string) (domain.Device, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Device{}, err
	}
	userUUID, _ := optionalUUID(userID)
	row, err := r.queries.UpsertDevice(ctx, db.UpsertDeviceParams{
		WebsiteID: websiteUUID, UserID: userUUID, Name: name,
		Platform: platform, ClientDeviceID: clientDeviceID,
	})
	if err != nil {
		return domain.Device{}, err
	}
	return device(row), nil
}

func (r *Repository) Devices(ctx context.Context, websiteID string) ([]domain.Device, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListDevices(ctx, websiteUUID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Device, 0, len(rows))
	for _, row := range rows {
		out = append(out, device(row))
	}
	return out, nil
}

func (r *Repository) DeviceByID(ctx context.Context, websiteID, deviceID string) (domain.Device, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Device{}, err
	}
	deviceUUID, err := parseUUID(deviceID)
	if err != nil {
		return domain.Device{}, err
	}
	row, err := r.queries.GetDevice(ctx, db.GetDeviceParams{ID: deviceUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.Device{}, mapErr(err)
	}
	return device(row), nil
}

func (r *Repository) RevokeDevice(ctx context.Context, websiteID, deviceID string) (domain.Device, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.Device{}, err
	}
	deviceUUID, err := parseUUID(deviceID)
	if err != nil {
		return domain.Device{}, err
	}
	row, err := r.queries.RevokeDevice(ctx, db.RevokeDeviceParams{ID: deviceUUID, WebsiteID: websiteUUID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Device{}, repository.ErrNotFound
		}
		return domain.Device{}, err
	}
	return device(row), nil
}

func (r *Repository) TouchDevice(ctx context.Context, deviceID string) error {
	deviceUUID, err := parseUUID(deviceID)
	if err != nil {
		return err
	}
	return r.queries.TouchDevice(ctx, deviceUUID)
}

func syncOperation(row db.SyncOperation) domain.SyncOperation {
	return domain.SyncOperation{
		ID: uuidString(row.ID), WebsiteID: uuidString(row.WebsiteID),
		DeviceID: uuidString(row.DeviceID), UserID: uuidString(row.UserID),
		ClientOperationID: row.ClientOperationID, Type: row.OperationType,
		Payload: json.RawMessage(row.Payload), Status: row.Status,
		Reason: row.Reason, ResultID: row.ResultID,
		CreatedAt: row.CreatedAt.Time, UpdatedAt: row.UpdatedAt.Time,
	}
}

func (r *Repository) SyncOperationByClientID(ctx context.Context, websiteID, clientOperationID string) (domain.SyncOperation, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.SyncOperation{}, err
	}
	row, err := r.queries.GetSyncOperation(ctx, db.GetSyncOperationParams{
		WebsiteID: websiteUUID, ClientOperationID: clientOperationID,
	})
	if err != nil {
		return domain.SyncOperation{}, mapErr(err)
	}
	return syncOperation(row), nil
}

func (r *Repository) SyncOperationByID(ctx context.Context, websiteID, operationID string) (domain.SyncOperation, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return domain.SyncOperation{}, err
	}
	operationUUID, err := parseUUID(operationID)
	if err != nil {
		return domain.SyncOperation{}, err
	}
	row, err := r.queries.GetSyncOperationByID(ctx, db.GetSyncOperationByIDParams{ID: operationUUID, WebsiteID: websiteUUID})
	if err != nil {
		return domain.SyncOperation{}, mapErr(err)
	}
	return syncOperation(row), nil
}

func (r *Repository) SaveSyncOperation(ctx context.Context, operation domain.SyncOperation) (domain.SyncOperation, error) {
	websiteUUID, err := parseUUID(operation.WebsiteID)
	if err != nil {
		return domain.SyncOperation{}, err
	}
	deviceUUID, _ := optionalUUID(operation.DeviceID)
	userUUID, _ := optionalUUID(operation.UserID)
	payload := []byte(operation.Payload)
	if len(payload) == 0 {
		payload = []byte("{}")
	}
	row, err := r.queries.CreateSyncOperation(ctx, db.CreateSyncOperationParams{
		WebsiteID: websiteUUID, DeviceID: deviceUUID, UserID: userUUID,
		ClientOperationID: operation.ClientOperationID, OperationType: operation.Type,
		Payload: payload, Status: operation.Status, Reason: operation.Reason,
		ResultID: operation.ResultID,
	})
	if err != nil {
		return domain.SyncOperation{}, mapErr(err)
	}
	return syncOperation(row), nil
}

func (r *Repository) UpdateSyncOperation(ctx context.Context, operationID, status, reason, resultID string) (domain.SyncOperation, error) {
	operationUUID, err := parseUUID(operationID)
	if err != nil {
		return domain.SyncOperation{}, err
	}
	row, err := r.queries.UpdateSyncOperation(ctx, db.UpdateSyncOperationParams{
		ID: operationUUID, Status: status, Reason: reason, ResultID: resultID,
	})
	if err != nil {
		return domain.SyncOperation{}, mapErr(err)
	}
	return syncOperation(row), nil
}

func (r *Repository) SyncOperations(ctx context.Context, websiteID string, limit, offset int) ([]domain.SyncOperation, error) {
	websiteUUID, err := parseUUID(websiteID)
	if err != nil {
		return nil, err
	}
	rows, err := r.queries.ListSyncOperations(ctx, db.ListSyncOperationsParams{
		WebsiteID: websiteUUID, Limit: int32(limit), Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SyncOperation, 0, len(rows))
	for _, row := range rows {
		out = append(out, syncOperation(row))
	}
	return out, nil
}
