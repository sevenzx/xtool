package bot

import (
	"context"
	"fmt"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/pkg/errors"
	"github.com/sevenzx/xtool"
)

// SendCardByEmail 通过邮箱发送卡片
func (b *Bot) SendCardByEmail(ctx context.Context, email, content string) (*larkim.CreateMessageRespData, error) {
	return b.SendCard(ctx, "email", email, content)
}

// SendCard 发送卡片消息
func (b *Bot) SendCard(ctx context.Context, receiveIdType, receiveId, content string) (*larkim.CreateMessageRespData, error) {
	return b.SendMsg(ctx, receiveIdType, receiveId, "interactive", content)
}

// SendTextByEmail 通过邮箱发送文本消息
func (b *Bot) SendTextByEmail(ctx context.Context, email, text string) (*larkim.CreateMessageRespData, error) {
	return b.SendText(ctx, "email", email, text)
}

// SendText 发送文本消息
func (b *Bot) SendText(ctx context.Context, receiveIdType, receiveId, text string) (*larkim.CreateMessageRespData, error) {
	params := TextMessageParams{
		Text: text,
	}
	content := xtool.ToString(params)
	return b.SendMsg(ctx, receiveIdType, receiveId, "text", content)
}

// SendMsg 发送消息
func (b *Bot) SendMsg(ctx context.Context, receiveIdType, receiveId, msgType, content string) (*larkim.CreateMessageRespData, error) {
	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType(receiveIdType).
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(receiveId).
			MsgType(msgType).
			Content(content).
			Build(),
		).Build()

	// 发起请求
	resp, err := b.Client.Im.Message.Create(ctx, req)

	// 处理错误
	if err != nil {
		return nil, errors.Wrap(err, fmt.Sprintf("bot(%s) send msg error", b.Id))
	}

	// 服务端错误处理
	if !resp.Success() {
		return nil, failError(resp.RequestId(), resp)
	}

	return resp.Data, nil
}

// MessageUrgentApp APP内消息加急
func (b *Bot) MessageUrgentApp(ctx context.Context, messageId, openId string) error {
	req := larkim.NewUrgentAppMessageReqBuilder().
		MessageId(messageId).
		UserIdType(`open_id`).
		UrgentReceivers(larkim.NewUrgentReceiversBuilder().
			UserIdList([]string{openId}).
			Build()).
		Build()

	// 发起请求
	resp, err := b.Client.Im.Message.UrgentApp(ctx, req)

	// 处理错误
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("bot(%s) message urgent app error", b.Id))
	}

	// 服务端错误处理
	if !resp.Success() {
		return failError(resp.RequestId(), resp)
	}

	return nil
}

// UpdateMessage 更新消息
func (b *Bot) UpdateMessage(ctx context.Context, messageId, content string) error {
	req := larkim.NewPatchMessageReqBuilder().
		MessageId(messageId).
		Body(larkim.NewPatchMessageReqBodyBuilder().
			Content(content).
			Build()).
		Build()

	// 发起请求
	resp, err := b.Client.Im.V1.Message.Patch(ctx, req)

	// 处理错误
	if err != nil {
		return errors.Wrap(err, fmt.Sprintf("bot(%s) message urgent app error", b.Id))
	}

	// 服务端错误处理
	if !resp.Success() {
		return failError(resp.RequestId(), resp)
	}

	return nil
}
