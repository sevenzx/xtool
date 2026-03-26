package bot

import (
	"context"

	larkapproval "github.com/larksuite/oapi-sdk-go/v3/service/approval/v4"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

// ListApprovalInstance 批量获取审批实例ID
func (b *Bot) ListApprovalInstance(ctx context.Context, approvalCode, startTime, endTime string) (
	[]string, error) {

	var (
		pageToken     = ""
		instanceCodes = make([]string, 0)
	)

	for {
		req := larkapproval.NewListInstanceReqBuilder().
			PageSize(100).
			ApprovalCode(approvalCode).
			PageToken(pageToken).
			StartTime(startTime).
			EndTime(endTime).
			Build()

		// 发起请求
		resp, err := b.Client.Approval.Instance.List(ctx, req)

		// 处理错误
		if err != nil {
			return instanceCodes, errors.Wrap(err, "approval list instance failed")
		}

		// 服务端错误处理
		if !resp.Success() {
			return instanceCodes, failError(resp.RequestId(), resp)
		}

		// 业务处理
		list := resp.Data.InstanceCodeList
		hasMore := lo.FromPtr(resp.Data.HasMore)
		pageToken = lo.FromPtr(resp.Data.PageToken)
		instanceCodes = append(instanceCodes, list...)
		if !hasMore {
			break
		}
	}
	return instanceCodes, nil
}

// GetApprovalInstance 获取审批实例详情
func (b *Bot) GetApprovalInstance(ctx context.Context, instanceCode string) (*larkapproval.GetInstanceRespData, error) {
	req := larkapproval.NewGetInstanceReqBuilder().
		InstanceId(instanceCode).
		Build()

	// 发起请求
	resp, err := b.Client.Approval.Instance.Get(ctx, req)

	// 处理错误
	if err != nil {
		return nil, errors.Wrap(err, "get approval instance failed")
	}

	// 服务端错误处理
	if !resp.Success() {
		return nil, failError(resp.RequestId(), resp)
	}

	// 业务处理
	return resp.Data, nil
}
