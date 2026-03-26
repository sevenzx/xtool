package bot

import (
	"fmt"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	"github.com/pkg/errors"
	"github.com/sevenzx/xtool"
)

// NewBot 新建一个飞书BOT
func NewBot(id, secret string, options ...lark.ClientOptionFunc) *Bot {
	b := &Bot{}
	b.Id = id
	// 获取Client
	b.Client = lark.NewClient(id, secret, options...)
	return b
}

// failError 失败错误
func failError(requestId string, resp interface{}) error {
	return errors.New(fmt.Sprintf("xtool: lark bot failed, request_id = %s, resp = %s", requestId, xtool.ToString(resp)))
}
