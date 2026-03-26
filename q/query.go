package q

import "github.com/pkg/errors"

// QueryParam 用于构建查询参数
type QueryParam struct {
	ObjName string
	Select  []string
	Where   interface{}
	Offset  int64
	Limit   int64
	OrderBy []Order
}

type Order struct {
	Type   OrderType
	Fields []string
}

type OrderType int

const (
	OrderTypeAsc OrderType = iota
	OrderTypeDesc
)

type Option func(*QueryParam)

func (q *QueryParam) Check() error {
	if q.ObjName == "" {
		return errors.New("QueryParam: object name is required")
	}
	if len(q.Select) == 0 {
		return errors.New("QueryParam: select fields is required")
	}
	return nil
}

func (q *QueryParam) UseOffsetAndLimit() bool {
	return q.Limit != 0
}

func Object(name string) Option {
	return func(q *QueryParam) {
		q.ObjName = name
	}
}

func Select(fieldAPINames ...string) Option {
	return func(q *QueryParam) {
		q.Select = append(q.Select, fieldAPINames...)
	}
}

func Where(condition interface{}) Option {
	return func(q *QueryParam) {
		q.Where = condition
	}
}

func Offset(offset int64) Option {
	return func(q *QueryParam) {
		q.Offset = offset
	}
}

func Limit(limit int64) Option {
	return func(q *QueryParam) {
		q.Limit = limit
	}
}

// OrderBy 排序
func OrderBy(orderBy ...Order) Option {
	return func(q *QueryParam) {
		q.OrderBy = append(q.OrderBy, orderBy...)
	}
}

// OrderByAsc 升序排序
func OrderByAsc(fields ...string) Order {
	return Order{
		Type:   OrderTypeAsc,
		Fields: fields,
	}
}

func OrderByDesc(fields ...string) Order {
	return Order{
		Type:   OrderTypeDesc,
		Fields: fields,
	}
}
