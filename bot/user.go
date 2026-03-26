package bot

import (
	"context"
	"fmt"

	larkcontact "github.com/larksuite/oapi-sdk-go/v3/service/contact/v3"
	"github.com/pkg/errors"
)

// GetOpenIdByEmails 通过邮箱获取open_id
func (b *Bot) GetOpenIdByEmails(ctx context.Context, emails []string) ([]*larkcontact.UserContactInfo, error) {
	return b.GetIdByTypeAndEmails(ctx, "open_id", emails)
}

// GetIdByTypeAndEmails 获取用户的id
func (b *Bot) GetIdByTypeAndEmails(ctx context.Context, userIdType string, emails []string) ([]*larkcontact.UserContactInfo, error) {
	// 创建请求对象
	req := larkcontact.NewBatchGetIdUserReqBuilder().
		UserIdType(userIdType).
		Body(larkcontact.NewBatchGetIdUserReqBodyBuilder().
			Emails(emails).
			IncludeResigned(true). // 包含离职员工
			Build()).
		Build()

	// 发起请求
	resp, err := b.Client.Contact.User.BatchGetId(ctx, req)

	// 处理错误
	if err != nil {
		return nil, errors.Wrap(err, fmt.Sprintf("xtool: get openid by emails error"))
	}

	// 服务端错误处理
	if !resp.Success() {
		return nil, failError(resp.RequestId(), resp)
	}

	return resp.Data.UserList, nil
}
