package xtool

import (
	"context"
	"fmt"
	"reflect"

	"github.com/byted-apaas/server-sdk-go/application"
	"github.com/byted-apaas/server-sdk-go/common/structs"
	"github.com/byted-apaas/server-sdk-go/service/data"
	"github.com/pkg/errors"
	"github.com/sevenzx/xtool/q"
)

const limit = 500

// BatchQuery 查询所有记录
/*
records, err := xtool.BatchQuery[xtool.IDLookup](context.Background(),
	q.Object("ObjName"),
	q.Select("_id"),
	q.Where(cond.Gt("_createdAt", 1735660800000)),
	q.Offset(0),
	q.Limit(10),
	q.OrderBy(
		q.OrderByAsc("_createdAt"),
		q.OrderByDesc("_id"),
	),
)*/
func BatchQuery[T BaseLookup](ctx context.Context, options ...q.Option) ([]*T, error) {
	params := &q.QueryParam{}
	for _, option := range options {
		option(params)
	}
	err := params.Check()
	if err != nil {
		return nil, err
	}

	query := application.Data.Object(params.ObjName).
		Where(params.Where).
		Select(params.Select...)
	if len(params.OrderBy) > 0 {
		for _, order := range params.OrderBy {
			if order.Type == q.OrderTypeAsc {
				query = query.OrderBy(order.Fields...)
			} else {
				query = query.OrderByDesc(order.Fields...)
			}
		}
	}
	if params.UseOffsetAndLimit() {
		query = query.Offset(params.Offset).Limit(params.Limit)
	}

	return batchQuery[T](ctx, query)
}

// batchQuery 批量查询
func batchQuery[T BaseLookup](ctx context.Context, query data.IQuery) ([]*T, error) {
	allRecords := make([]*T, 0)
	err := query.FindStream(
		ctx,
		reflect.TypeOf(new(T)),
		nil,
		structs.FindStreamParam{
			IDGetter: func(record interface{}) (id int64, err error) {
				lookup, ok := record.(T)
				if !ok {
					return 0, errors.New(fmt.Sprintf("IDGetter: should be xtool.BaseLookup, but %T", record))
				}
				return lookup.GetRecordId(), nil
			},
			Handler: func(ctx context.Context, data *structs.FindStreamData) error {
				for i := 0; i < reflect.ValueOf(data.Records).Elem().Len(); i++ {
					record, ok := reflect.ValueOf(data.Records).Elem().Index(i).Interface().(T)
					if !ok {
						return errors.New(fmt.Sprintf("Handler: should be xtool.BaseLookup, but %T", reflect.ValueOf(data.Records).Elem().Index(i).Interface()))
					}
					allRecords = append(allRecords, &record)
				}
				// doSomething
				return nil
			},
		},
	)
	if err != nil {
		return nil, err
	}

	return allRecords, nil
}

// BatchCreate 批量创建
func BatchCreate[T any](ctx context.Context, objName string, records []T) error {
	slices := ChunkSlice(records, limit)
	for i, slice := range slices {
		_, err := application.Data.Object(objName).BatchCreate(ctx, slice)
		if err != nil {
			return errors.Wrapf(err, "xtool: BatchCreate(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
	}
	return nil
}

// BatchCreateReturnRecordID 批量创建并返回记录ID
func BatchCreateReturnRecordID[T any](ctx context.Context, objName string, records []T) (ids []int64, err error) {
	ids = make([]int64, 0)
	slices := ChunkSlice(records, limit)
	for i, slice := range slices {
		tempIDs, err := application.Data.Object(objName).BatchCreate(ctx, slice)
		if err != nil {
			return nil, errors.Wrapf(err, "xtool: BatchCreate(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
		ids = append(ids, tempIDs...)
	}
	return ids, nil
}

// BatchUpdate 批量更新
func BatchUpdate(ctx context.Context, objName string, recordMap map[int64]interface{}) error {
	updateMapList := ChunkMap(recordMap, limit)
	for i, updateMap := range updateMapList {
		err := application.Data.Object(objName).BatchUpdate(ctx, updateMap)
		if err != nil {
			return errors.Wrapf(err, "xtool: BatchUpdate(%s) times = %d/%d fail", objName, i+1, len(updateMapList))
		}
	}
	return nil
}

// BatchDelete 批量删除
func BatchDelete(ctx context.Context, objName string, ids []int64) error {
	slices := ChunkSlice(ids, limit)
	for i, slice := range slices {
		err := application.Data.Object(objName).BatchDelete(ctx, slice)
		if err != nil {
			return errors.Wrapf(err, "xtool: BatchDelete(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
	}
	return nil
}

// BatchDeleteByCond 通过筛选条件批量删除
func BatchDeleteByCond(ctx context.Context, objName string, cond interface{}) error {
	if objName == "" {
		return errors.New("xtool: BatchDeleteByCond objectName is empty")
	}
	records, err := BatchQuery[IDLookup](ctx, q.Object(objName), q.Where(cond), q.Select("_id"))
	if err != nil {
		return errors.Wrap(err, "xtool: BatchDeleteByCond")
	}
	ids := make([]int64, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.GetRecordId())
	}
	err = BatchDelete(ctx, objName, ids)
	if err != nil {
		return errors.Wrap(err, "xtool: BatchDeleteByCond")
	}
	return nil
}
