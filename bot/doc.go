package bot

import (
	"context"
	"fmt"

	larkdocx "github.com/larksuite/oapi-sdk-go/v3/service/docx/v1"
	"github.com/pkg/errors"
)

// GetDocRawContent 获取云文档纯文本内容
// https://open.larkoffice.com/document/server-docs/docs/docs/docx-v1/document/raw_content
func (b *Bot) GetDocRawContent(ctx context.Context, documentID string, lang int) (*string, error) {
	req := larkdocx.NewRawContentDocumentReqBuilder().
		DocumentId(documentID).
		Lang(lang).
		Build()

	// 发起请求
	resp, err := b.Client.Docx.V1.Document.RawContent(ctx, req)

	// 处理错误
	if err != nil {
		return nil, errors.Wrap(err, fmt.Sprintf("bot(%s) get cloud doc raw centent error", b.Id))
	}

	// 服务端错误处理
	if !resp.Success() {
		return nil, failError(resp.RequestId(), resp)
	}

	return resp.Data.Content, nil
}
