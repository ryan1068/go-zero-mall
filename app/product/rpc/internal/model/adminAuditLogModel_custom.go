package model

import "context"

// InsertAudit writes one admin audit record.
func (m *customAdminAuditLogModel) InsertAudit(ctx context.Context, adminID int64, action, targetType string, targetID int64, detail string) error {
	_, err := m.Insert(ctx, &AdminAuditLog{
		AdminId:    adminID,
		Action:     action,
		TargetType: targetType,
		TargetId:   targetID,
		Detail:     detail,
	})
	return err
}
