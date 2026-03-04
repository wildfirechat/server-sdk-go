package proto

import (
	"google.golang.org/protobuf/proto"
)

// UnmarshalMessageContent 从字节数组解析 MessageContent
// 用于从数据库读取消息内容字段后解码
func UnmarshalMessageContent(data []byte) (*MessageContent, error) {
	msg := &MessageContent{}
	if err := proto.Unmarshal(data, msg); err != nil {
		return nil, err
	}
	return msg, nil
}
