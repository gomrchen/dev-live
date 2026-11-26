package v1

import (
	"context"

	apiV1 "go_source/api/v1"
	logicV1 "go_source/logic/v1"
)

// AuditList 审计日志列表
func (c *adminController) AuditList(ctx context.Context, req *apiV1.AdminAuditListReq) (*apiV1.AdminAuditListRes, error) {
	return logicV1.Admin().AuditList(ctx, req)
}
