package xtool

import (
	"github.com/byted-apaas/server-sdk-go/service/data/field_type/faassdk"
)

// BaseLookup 泛型
type BaseLookup interface {
	GetRecordId() int64
}

// Lookup 昆仑对象
type Lookup struct {
	ID        int64                 `json:"_id"`
	Name      *faassdk.Multilingual `json:"_name"`
	CreatedAt int64                 `json:"_createdAt"`
	UpdatedAt int64                 `json:"_updatedAt"`
}

func (l Lookup) GetRecordId() int64 {
	return l.ID
}

// IDLookup 仅仅含有_id的Lookup
type IDLookup struct {
	ID int64 `json:"_id"`
}

func (l IDLookup) GetRecordId() int64 {
	return l.ID
}

// NameLookup 带_id和_name的Lookup
type NameLookup struct {
	ID   int64                 `json:"_id"`
	Name *faassdk.Multilingual `json:"_name"`
}

func (l NameLookup) GetRecordId() int64 {
	return l.ID
}

// TimeLookup 带有更新时间和创建时间的Lookup
type TimeLookup struct {
	ID        int64 `json:"_id"`
	CreatedAt int64 `json:"_createdAt"`
	UpdatedAt int64 `json:"_updatedAt"`
}

func (l TimeLookup) GetRecordId() int64 {
	return l.ID
}

// FlowLookup 流程中的对象
type FlowLookup struct {
	ID       int64                 `json:"id"`
	I18nName *faassdk.Multilingual `json:"i18n_name"`
	Name     string                `json:"name"`
}

func (l FlowLookup) GetRecordId() int64 {
	return l.ID
}

// Multilingual 多语(OpenAPI查出来的多语类型)
type Multilingual struct {
	ZH string `json:"zh_CN"`
	EN string `json:"en_US"`
}

// OpenAPIOption OpenAPI的选项
type OpenAPIOption struct {
	ApiName string `json:"apiName"`
}

// OpenAPILabelOption OpenAPI的选项带Label
type OpenAPILabelOption struct {
	ApiName string       `json:"apiName"`
	Label   Multilingual `json:"label"`
}
