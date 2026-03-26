package xtool

import (
	"strings"

	"github.com/google/uuid"
)

type ErrorCode struct {
	Code    int
	Message string
}

var (
	ParamsError       = ErrorCode{Code: 10001, Message: "params error"}
	SysError          = ErrorCode{Code: 20001, Message: "system error"}
	TimeoutError      = ErrorCode{Code: 20002, Message: "invoke timeout"}
	ApaasError        = ErrorCode{Code: 20003, Message: "aPaaS error"}
	NoPermissionError = ErrorCode{Code: 20004, Message: "no permission"}
)

type Result struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data"`
	RequestId string      `json:"request_id"`
}

func NewResult() *Result {
	return &Result{
		RequestId: strings.ToUpper(uuid.New().String()),
	}
}

func (r *Result) Success(data interface{}) (*Result, error) {
	r.Code = 0
	r.Message = "success"
	r.Data = data
	return r, nil
}

func (r *Result) SuccessWithMessage(data interface{}, message string) (*Result, error) {
	r.Code = 0
	r.Message = message
	r.Data = data
	return r, nil
}

func (r *Result) FailWithMessage(data interface{}, message string) (*Result, error) {
	r.Code = -1
	r.Message = message
	r.Data = data
	return r, nil
}

func (r *Result) ErrorWithMessage(message string) (*Result, error) {
	r.Code = -1
	r.Message = message
	r.Data = nil
	return r, nil
}

func (r *Result) Error(ec ErrorCode) (*Result, error) {
	r.Code = ec.Code
	r.Message = ec.Message
	r.Data = nil
	return r, nil
}
