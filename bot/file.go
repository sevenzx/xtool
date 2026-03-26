package bot

import (
	"bytes"
	"context"
	"fmt"

	"github.com/byted-apaas/server-sdk-go/application"
	"github.com/byted-apaas/server-sdk-go/common/structs"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
	"github.com/pkg/errors"
	"github.com/sevenzx/xtool"
)

// UploadApaasImg 将aPaaS的图片上传至Feishu 获得ImageKey
// id 可以使用aPaaS的image的SourceId、Token 推荐使用SourceId
func (b *Bot) UploadApaasImg(ctx context.Context, id string) (string, error) {
	file, err := application.Resources.File.Download(ctx, id)
	if err != nil {
		return "", errors.Wrap(err, "could not download image")
	}
	// 创建请求对象
	req := larkim.NewCreateImageReqBuilder().
		Body(larkim.NewCreateImageReqBodyBuilder().
			ImageType("message").
			Image(bytes.NewReader(file)).
			Build()).
		Build()
	// 发起请求
	resp, err := b.Client.Im.V1.Image.Create(ctx, req)
	if err != nil {
		return "", errors.Wrap(err, "can't create image")
	}

	// 服务端错误处理
	if !resp.Success() {
		return "", failError(resp.RequestId(), resp)
	}

	return *resp.Data.ImageKey, nil
}

// UploadApaasCompressImg 将aPaaS的图片压缩上传至Feishu 获得ImageKey
func (b *Bot) UploadApaasCompressImg(ctx context.Context, id string, quality int) (string, error) {
	file, err := application.Resources.File.Download(ctx, id)
	if err != nil {
		return "", errors.Wrap(err, "could not download image")
	}
	file, err = xtool.CompressImage(file, quality)
	if err != nil {
		return "", err
	}
	// 创建请求对象
	req := larkim.NewCreateImageReqBuilder().
		Body(larkim.NewCreateImageReqBodyBuilder().
			ImageType("message").
			Image(bytes.NewReader(file)).
			Build()).
		Build()
	// 发起请求
	resp, err := b.Client.Im.V1.Image.Create(ctx, req)
	if err != nil {
		return "", errors.Wrap(err, "can't create image")
	}

	// 服务端错误处理
	if !resp.Success() {
		return "", failError(resp.RequestId(), resp)
	}

	return *resp.Data.ImageKey, nil
}

// UploadMessageImage2Apaas 将飞书聊天记录中的图片上传至aPaaS
func (b *Bot) UploadMessageImage2Apaas(ctx context.Context, messageId, imageKey string) (*structs.Attachment, error) {
	// 创建请求对象
	req := larkim.NewGetMessageResourceReqBuilder().MessageId(messageId).FileKey(imageKey).Type("image").Build()
	resp, err := b.Client.Im.V1.MessageResource.Get(ctx, req)
	if err != nil {
		return nil, errors.Wrap(err, "can't get image")
	}
	// 服务端错误处理
	if !resp.Success() {
		return nil, failError(resp.RequestId(), resp)
	}
	fileName := fmt.Sprintf("%s.png", imageKey)
	return application.Resources.File.UploadByReader(ctx, fileName, resp.File, 0)
}
