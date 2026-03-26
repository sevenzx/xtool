// 使用模板卡片

package card

import "github.com/bytedance/sonic"

type TemplateCard struct {
	Type string           `json:"type"`
	Data TemplateCardData `json:"data"`
}

type TemplateCardData struct {
	TemplateId       string `json:"template_id"`
	TemplateVariable any    `json:"template_variable"`
}

type TemplateCardOption func(*TemplateCard)

// WithTemplateId 设置卡片模板id
func WithTemplateId(id string) TemplateCardOption {
	return func(content *TemplateCard) {
		content.Data.TemplateId = id
	}
}

// WithVariable 设置模板卡片变量
func WithVariable(variable any) TemplateCardOption {
	return func(content *TemplateCard) {
		content.Data.TemplateVariable = variable
	}
}

// SetTemplateCard 设置模板卡片
// https://open.feishu.cn/cardkit
func SetTemplateCard(options ...TemplateCardOption) *TemplateCard {
	c := &TemplateCard{}
	c.Type = "template"
	for _, option := range options {
		option(c)
	}
	return c
}

// GetTemplateCardContent 获取模板卡片内容
// https://open.feishu.cn/cardkit
func GetTemplateCardContent(id string, variable any) string {
	tempCard := SetTemplateCard(
		WithTemplateId(id),
		WithVariable(variable),
	)
	content, _ := sonic.Marshal(tempCard)
	return string(content)
}
