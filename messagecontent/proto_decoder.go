package messagecontent

import (
	"encoding/base64"
	"fmt"

	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/proto"
)

// DecodeProtoMessageContent 从 protobuf MessageContent 解码为 MessageContent 接口
// 用于从数据库读取消息内容后解码
func DecodeProtoMessageContent(protoContent *proto.MessageContent) (MessageContent, error) {
	if protoContent == nil {
		return nil, fmt.Errorf("proto content is nil")
	}

	// 将 protobuf MessageContent 转换为 MessagePayload
	payload := &pojos.MessagePayload{
		Type:              int(protoContent.GetType()),
		SearchableContent: protoContent.GetSearchableContent(),
		PushContent:       protoContent.GetPushContent(),
		Content:           protoContent.GetContent(),
		Base64edData:      base64Encode(protoContent.GetData()),
		MediaType:         int(protoContent.GetMediaType()),
		RemoteMediaUrl:    protoContent.GetRemoteMediaUrl(),
		PersistFlag:       int(protoContent.GetPersistFlag()),
		ExpireDuration:    int(protoContent.GetExpireDuration()),
		MentionedType:     int(protoContent.GetMentionedType()),
		MentionedTarget:   protoContent.GetMentionedTarget(),
		Extra:             protoContent.GetExtra(),
		PushData:          protoContent.GetPushData(),
	}

	// 根据消息类型创建对应的消息内容实例
	var msgContent MessageContent

	switch payload.Type {
	case MessageContentType_Text:
		msgContent = &TextMessageContent{}
	case MessageContentType_Image:
		msgContent = &ImageMessageContent{}
	case MessageContentType_Voice:
		msgContent = &SoundMessageContent{}
	case MessageContentType_Video:
		msgContent = &VideoMessageContent{}
	case MessageContentType_Location:
		msgContent = &LocationMessageContent{}
	case MessageContentType_File:
		msgContent = &FileMessageContent{}
	case MessageContentType_Sticker:
		msgContent = &StickerMessageContent{}
	case MessageContentType_Link:
		msgContent = &LinkMessageContent{}
	case MessageContentType_Card:
		msgContent = &CardMessageContent{}
	case MessageContentType_Recall:
		msgContent = &RecallMessageContent{}
	case MessageContentType_Tip:
		msgContent = &TipNotificationMessageContent{}
	case MessageContentType_StreamText_Generating:
		msgContent = &StreamTextGeneratingMessageContent{}
	case MessageContentType_StreamText_Generated:
		msgContent = &StreamTextGeneratedMessageContent{}
	case MessageContentType_RichNotification:
		msgContent = &RichNotificationMessageContent{}
	case MessageContentType_Articles:
		msgContent = &ArticlesMessageContent{}
	default:
		// 未知消息类型，返回基础消息内容
		msgContent = &UnknownMessageContent{}
	}

	// 解码 payload
	if err := msgContent.Decode(payload); err != nil {
		return nil, fmt.Errorf("decode message content failed: %v", err)
	}

	return msgContent, nil
}

// base64Encode 将字节数组编码为 base64 字符串
func base64Encode(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(data)
}

// UnknownMessageContent 未知消息内容类型
// 用于处理未定义的消息类型
type UnknownMessageContent struct {
	BaseMessageContent
	Payload *pojos.MessagePayload
}

// NewUnknownMessageContent 创建未知消息内容
func NewUnknownMessageContent() *UnknownMessageContent {
	return &UnknownMessageContent{
		BaseMessageContent: BaseMessageContent{Type: 0},
	}
}

// Encode 编码为 MessagePayload
func (u *UnknownMessageContent) Encode() *pojos.MessagePayload {
	if u.Payload != nil {
		return u.Payload
	}
	return &pojos.MessagePayload{Type: u.Type}
}

// Decode 从 MessagePayload 解码
func (u *UnknownMessageContent) Decode(payload *pojos.MessagePayload) error {
	u.Type = payload.Type
	u.Payload = payload
	return nil
}

// GetContentType 获取消息内容类型描述
func GetContentType(content MessageContent) string {
	switch content.(type) {
	case *TextMessageContent:
		return "文本消息"
	case *ImageMessageContent:
		return "图片消息"
	case *SoundMessageContent:
		return "语音消息"
	case *VideoMessageContent:
		return "视频消息"
	case *LocationMessageContent:
		return "位置消息"
	case *FileMessageContent:
		return "文件消息"
	case *StickerMessageContent:
		return "动态表情消息"
	case *LinkMessageContent:
		return "链接消息"
	case *CardMessageContent:
		return "名片消息"
	case *RecallMessageContent:
		return "撤回消息"
	case *TipNotificationMessageContent:
		return "提醒消息"
	case *StreamTextGeneratingMessageContent:
		return "流式文本生成中"
	case *StreamTextGeneratedMessageContent:
		return "流式文本生成完成"
	case *RichNotificationMessageContent:
		return "富通知消息"
	case *ArticlesMessageContent:
		return "文章消息"
	default:
		return fmt.Sprintf("未知消息类型(%d)", content.GetType())
	}
}

// GetMessageSummary 获取消息摘要
func GetMessageSummary(content MessageContent) string {
	switch c := content.(type) {
	case *TextMessageContent:
		return c.Text
	case *ImageMessageContent:
		return c.RemoteMediaUrl
	case *SoundMessageContent:
		return c.RemoteMediaUrl
	case *VideoMessageContent:
		return c.RemoteMediaUrl
	case *LocationMessageContent:
		return c.Title
	case *FileMessageContent:
		return c.Name
	case *StickerMessageContent:
		return c.RemoteMediaUrl
	case *LinkMessageContent:
		return c.Url
	case *CardMessageContent:
		return c.Target
	default:
		return ""
	}
}
