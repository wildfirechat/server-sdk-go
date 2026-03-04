package utilities

import (
	"encoding/json"
	"fmt"
)

// TypedResult 带类型的结果结构
type TypedResult[T any] struct {
	Code   int    `json:"code"`
	Msg    string `json:"msg"`
	Result T      `json:"result"`
}

// GetErrorCodeMsg 获取错误码消息
func (r *TypedResult[T]) GetErrorCodeMsg() string {
	return r.Msg
}

// IsSuccess 检查是否成功
func (r *TypedResult[T]) IsSuccess() bool {
	return r.Code == 0
}

// WrapResult 包装通用的IMResult为具体类型的结果
func WrapResult[T any](genericResult *IMResult) (*TypedResult[T], error) {
	if genericResult == nil {
		return nil, fmt.Errorf("result is nil")
	}
	
	typedResult := &TypedResult[T]{
		Code: genericResult.Code,
		Msg:  genericResult.Msg,
	}
	
	if genericResult.Result != nil {
		// 将Result转为JSON再解析为目标类型
		data, err := json.Marshal(genericResult.Result)
		if err != nil {
			return nil, fmt.Errorf("marshal result failed: %v", err)
		}
		
		var result T
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, fmt.Errorf("unmarshal result failed: %v", err)
		}
		typedResult.Result = result
	}
	
	return typedResult, nil
}
