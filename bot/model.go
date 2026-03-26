package bot

import lark "github.com/larksuite/oapi-sdk-go/v3"

// Bot 飞书bot
type Bot struct {
	Id     string
	Client *lark.Client
}

// TextMessageParams 文本消息参数
type TextMessageParams struct {
	Text string `json:"text"`
}
