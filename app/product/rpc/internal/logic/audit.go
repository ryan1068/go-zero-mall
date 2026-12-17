package logic

import (
	"context"

	"go-zero-mall/pkg/auth"
	"go-zero-mall/product-rpc/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

// audit writes an admin operation audit record. Audit failures are logged but
// never fail the business operation they describe.
func audit(ctx context.Context, svcCtx *svc.ServiceContext, action, targetType string, targetID int64, detail string) {
	adminID, _ := auth.UserIDFromIncoming(ctx)
	if err := svcCtx.AdminAuditLogModel.InsertAudit(ctx, adminID, action, targetType, targetID, detail); err != nil {
		logx.WithContext(ctx).Errorf("write audit log failed: %v", err)
	}
}
