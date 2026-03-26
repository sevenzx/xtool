package bot

import (
	"context"
	"fmt"

	larkdrive "github.com/larksuite/oapi-sdk-go/v3/service/drive/v1"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

// ListFolderFileMetaInfo 获取文件夹下所有文件的元信息
// https://open.larkoffice.com/document/server-docs/docs/drive-v1/folder/list
func (b *Bot) ListFolderFileMetaInfo(ctx context.Context, folderToken string) ([]*larkdrive.File, error) {
	var (
		files     = make([]*larkdrive.File, 0)
		pageToken = ""
	)
	for {
		req := larkdrive.NewListFileReqBuilder().
			FolderToken(folderToken).
			OrderBy(`EditedTime`).
			Direction(`DESC`).
			PageToken(pageToken).
			Build()

		// 发起请求
		resp, err := b.Client.Drive.V1.File.List(ctx, req)
		if err != nil {
			return nil, errors.Wrap(err, fmt.Sprintf("bot(%s) list folder file meta info error", b.Id))
		}
		if !resp.Success() {
			return nil, failError(resp.RequestId(), resp)
		}

		// 没有文件就break
		if len(resp.Data.Files) == 0 {
			break
		}
		files = append(files, resp.Data.Files...)

		// 判断是翻页还是没有更多数据break
		if lo.FromPtr(resp.Data.HasMore) {
			pageToken = lo.FromPtr(resp.Data.NextPageToken)
		} else {
			break
		}
	}

	return files, nil
}
