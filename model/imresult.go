package model

import "github.com/wildfirechat/server-sdk-go/common"

// IMResult 封装所有API调用的返回结果
type IMResult struct {
	Code   int         `json:"code"`
	Msg    string      `json:"msg"`
	Result interface{} `json:"result"`
}

// GetErrorCode 获取错误码枚举
func (r *IMResult) GetErrorCode() common.ErrorCode {
	return common.FromCode(r.Code)
}

// IsSuccess 检查是否成功
func (r *IMResult) IsSuccess() bool {
	return r.Code == 0
}
