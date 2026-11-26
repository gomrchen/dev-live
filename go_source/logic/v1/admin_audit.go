package v1

import (
	"context"

	commonV1 "go_source/api/common"
	apiV1 "go_source/api/v1"
	daoV1 "go_source/dao"

	"github.com/gogf/gf/v2/errors/gerror"
)

// AuditList 审计日志列表
func (s *sAdmin) AuditList(ctx context.Context, req *apiV1.AdminAuditListReq) (*apiV1.AdminAuditListRes, error) {
	page, size := normalizePage(req.Page, req.Size)
	model := daoV1.AuditLog.Ctx(ctx)
	total, err := model.Count()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询审计日志失败")
	}
	records, err := model.OrderDesc("id").Limit((page-1)*size, size).All()
	if err != nil {
		return nil, gerror.WrapCode(commonV1.ErrDbError, err, "查询审计日志失败")
	}
	list := make([]apiV1.AdminAuditItem, 0, len(records))
	for _, rec := range records {
		list = append(list, apiV1.AdminAuditItem{
			ID:         rec["id"].Uint64(),
			Username:   rec["username"].String(),
			Role:       rec["role"].String(),
			IP:         rec["ip"].String(),
			Method:     rec["method"].String(),
			Path:       rec["path"].String(),
			StatusCode: rec["status_code"].Int(),
			CreatedAt:  rec["created_at"].String(),
		})
	}
	return &apiV1.AdminAuditListRes{List: list, Total: total}, nil
}
