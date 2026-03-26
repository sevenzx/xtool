package xtool

import (
	"context"

	"github.com/byted-apaas/server-sdk-go/application"
	"github.com/pkg/errors"
	"github.com/sevenzx/xtool/q"
)

const appLimit = 100

// AppBatchQuery 使用OpenAPI查询所有记录
func AppBatchQuery[T BaseLookup](ctx context.Context, app *application.Application, options ...q.Option) ([]*T, error) {
	params := &q.QueryParam{}
	for _, option := range options {
		option(params)
	}
	err := params.Check()
	if err != nil {
		return nil, err
	}

	query := app.Data.Object(params.ObjName).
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

// AppBatchCreate 使用OpenAPI批量创建
func AppBatchCreate[T any](ctx context.Context, app *application.Application, objName string, records []T) error {
	slices := ChunkSlice(records, appLimit)
	for i, slice := range slices {
		_, err := app.Data.Object(objName).BatchCreate(ctx, slice)
		if err != nil {
			return errors.Wrapf(err, "xtool: AppBatchCreate(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
	}
	return nil
}

// AppBatchCreateReturnRecordID 使用OpenAPI批量创建并返回记录ID
func AppBatchCreateReturnRecordID[T any](ctx context.Context, app *application.Application, objName string, records []T) (ids []int64, err error) {
	slices := ChunkSlice(records, appLimit)
	for i, slice := range slices {
		tempIDs, err := app.Data.Object(objName).BatchCreate(ctx, slice)
		if err != nil {
			return nil, errors.Wrapf(err, "xtool: AppBatchCreateReturnRecordID(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
		ids = append(ids, tempIDs...)
	}
	return ids, nil
}

// AppBatchUpdate 使用OpenAPI批量更新
func AppBatchUpdate(ctx context.Context, app *application.Application, objName string, recordMap map[int64]interface{}) error {
	updateMapList := ChunkMap(recordMap, appLimit)
	for i, updateMap := range updateMapList {
		err := app.Data.Object(objName).BatchUpdate(ctx, updateMap)
		if err != nil {
			return errors.Wrapf(err, "xtool: AppBatchUpdate(%s) times = %d/%d fail", objName, i+1, len(updateMapList))
		}
	}
	return nil
}

// AppBatchDelete 使用OpenAPI批量删除
func AppBatchDelete(ctx context.Context, app *application.Application, objName string, ids []int64) error {
	slices := ChunkSlice(ids, appLimit)
	for i, slice := range slices {
		err := app.Data.Object(objName).BatchDelete(ctx, slice)
		if err != nil {
			return errors.Wrapf(err, "xtool: AppBatchDelete(%s) times = %d/%d fail", objName, i+1, len(slices))
		}
	}
	return nil
}

// AppBatchDeleteByCond 使用OpenAPI通过筛选条件批量删除
func AppBatchDeleteByCond(ctx context.Context, app *application.Application, objName string, cond interface{}) error {
	if objName == "" {
		return errors.New("xtool: AppBatchDeleteByCond objectName is empty")
	}
	records, err := AppBatchQuery[IDLookup](ctx, app, q.Object(objName), q.Where(cond), q.Select("_id"))
	if err != nil {
		return errors.Wrap(err, "xtool: AppBatchDeleteByCond")
	}
	ids := make([]int64, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.GetRecordId())
	}
	err = AppBatchDelete(ctx, app, objName, ids)
	if err != nil {
		return errors.Wrap(err, "xtool: AppBatchDeleteByCond")
	}
	return nil
}
