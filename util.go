package xtool

import (
	"github.com/bytedance/sonic"
	"github.com/samber/lo"
	"reflect"
)

// ChunkMap 将map分成多份小map
func ChunkMap[K comparable, V any](m map[K]V, limit int) []map[K]V {
	total := len(m)
	num := (total + limit - 1) / limit
	maps := make([]map[K]V, num)
	if num == 0 {
		return maps
	}
	// 拿到所有的key
	keys := lo.Keys(m)
	// 分页
	for i := 0; i < num; i++ {
		start := i * limit
		end := (i + 1) * limit
		end = lo.Ternary(end > total, total, end)
		keyList := keys[start:end]
		tempMap := make(map[K]V, end-start)
		for _, key := range keyList {
			tempMap[key] = m[key]
		}
		maps[i] = tempMap
	}
	return maps
}

// ChunkSlice 将slice分成多份小slice
func ChunkSlice[T any](slice []T, limit int) [][]T {
	total := len(slice)
	num := (total + limit - 1) / limit
	slices := make([][]T, 0, num)
	if num == 0 {
		return slices
	}
	for i := 0; i < num; i++ {
		start := i * limit
		end := (i + 1) * limit
		end = lo.Ternary(end > total, total, end)
		tempList := slice[start:end]
		slices = append(slices, tempList)
	}
	return slices
}

// ToString 转成字符串
func ToString(data any) string {
	s, _ := sonic.MarshalString(data)
	return s
}

// GetStructJsonTags 获取结构体的json tag
func GetStructJsonTags(rts ...reflect.Type) (tags []string) {
	return GetStructTags("json", rts...)
}

// GetStructTags 获取结构体的指定tag
func GetStructTags(tagName string, rts ...reflect.Type) (tags []string) {
	tags = make([]string, 0)
	for _, rt := range rts {
		// 遍历结构体的所有字段
		for i := 0; i < rt.NumField(); i++ {
			field := rt.Field(i)
			jsonTag := field.Tag.Get(tagName) // 获取json tag
			if jsonTag != "" {
				tags = append(tags, jsonTag)
			}
		}
	}
	// 去重
	tags = lo.Uniq(tags)
	return
}
