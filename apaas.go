package xtool

import (
	"context"

	"github.com/byted-apaas/server-sdk-go/application"
	"github.com/byted-apaas/server-sdk-go/common/structs/intern"
	"github.com/byted-apaas/server-sdk-go/service/data/field_type/faassdk"
	"github.com/samber/lo"
)

// SetMultilingual 设置多语字段
func SetMultilingual(m Multilingual) faassdk.Multilingual {
	if m.ZH == "" && m.EN == "" {
		panic("should set one language")
	}
	var ml faassdk.Multilingual
	if m.ZH != "" {
		ml = append(ml, &intern.MultilingualItem{
			LanguageCode: intern.LanguageCodeZH,
			Text:         m.ZH,
		})
	}
	if m.EN != "" {
		ml = append(ml, &intern.MultilingualItem{
			LanguageCode: intern.LanguageCodeEN,
			Text:         m.EN,
		})
	}
	return ml
}

// GetZHFromMultilingual 从Multilingual中获取中文
func GetZHFromMultilingual(ml faassdk.Multilingual) string {
	for _, item := range ml {
		if item.LanguageCode == intern.LanguageCodeZH {
			return item.Text
		}
	}
	return ""
}

// GetENFromMultilingual 从Multilingual中获取英文
func GetENFromMultilingual(ml faassdk.Multilingual) string {
	for _, item := range ml {
		if item.LanguageCode == intern.LanguageCodeEN {
			return item.Text
		}
	}
	return ""
}

// IsDev 是否是测试环境
func IsDev(ctx context.Context) (bool, error) {
	info, err := application.Tenant.GetTenantInfo(ctx)
	if err != nil {
		return false, err
	} else {
		// 4是测试环境
		return info.Type == 4, nil
	}
}

// GetObjectAllFields 获取对象的所有字段
func GetObjectAllFields(ctx context.Context, objName string) ([]string, error) {
	fieldsMap := make(map[string]any)
	err := application.Metadata.Object(objName).GetFields(ctx, &fieldsMap)
	if err != nil {
		return nil, err
	}
	keys := lo.Keys(fieldsMap)
	fields := make([]string, 0, len(keys))
	for _, key := range keys {
		data := fieldsMap[key]
		fieldMap := data.(map[string]any)
		fields = append(fields, fieldMap["apiName"].(string))
	}
	return fields, nil
}
