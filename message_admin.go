package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// MessageAdmin 消息管理类
type MessageAdmin struct{}

// NewMessageAdmin 创建消息管理实例
func NewMessageAdmin() *MessageAdmin {
	return &MessageAdmin{}
}

// SendMessage 发送消息
func (m *MessageAdmin) SendMessage(sender string, conversation pojos.Conversation,
	payload pojos.MessagePayload) (*utilities.IMResult, error) {
	return m.SendMessageWithOptions(sender, conversation, payload, nil, false)
}

// SendMessageWithToUsers 发送消息（指定接收用户）
func (m *MessageAdmin) SendMessageWithToUsers(sender string, conversation pojos.Conversation,
	payload pojos.MessagePayload, toUsers []string) (*utilities.IMResult, error) {
	return m.SendMessageWithOptions(sender, conversation, payload, toUsers, false)
}

// SendMessageWithOptions 发送消息（完整参数）
func (m *MessageAdmin) SendMessageWithOptions(sender string, conversation pojos.Conversation,
	payload pojos.MessagePayload, toUsers []string, isUserMessage bool) (*utilities.IMResult, error) {

	messageData := pojos.SendMessageData{
		Sender:      sender,
		Conv:        conversation,
		Payload:     payload,
		ToUsers:     toUsers,
		UserMessage: isUserMessage,
	}

	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Send, messageData)
}

// RecallMessage 撤回消息
func (m *MessageAdmin) RecallMessage(operator string, messageUid int64) (*utilities.IMResult, error) {
	messageData := pojos.RecallMessageData{
		Operator:   operator,
		MessageUid: messageUid,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Recall, messageData)
}

// DeleteMessage 删除消息
func (m *MessageAdmin) DeleteMessage(messageUid int64) (*utilities.IMResult, error) {
	deleteMessageData := pojos.DeleteMessageData{
		MessageUid: messageUid,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Delete, deleteMessageData)
}

// ClearUserMessages 清除用户消息
func (m *MessageAdmin) ClearUserMessages(userId string, conversation pojos.Conversation,
	fromTime, toTime int64) (*utilities.IMResult, error) {

	clearUserMessages := pojos.InputClearUserMessages{
		UserId:       userId,
		Conversation: conversation,
		FromTime:     fromTime,
		ToTime:       toTime,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Clear_By_User, clearUserMessages)
}

// UpdateMessageContent 更新消息内容
func (m *MessageAdmin) UpdateMessageContent(operator string, messageUid int64,
	payload pojos.MessagePayload, distribute bool) (*utilities.IMResult, error) {

	distributeInt := 0
	if distribute {
		distributeInt = 1
	}

	updateMessageContentData := pojos.UpdateMessageContentData{
		Operator:        operator,
		MessageUid:      messageUid,
		Payload:         payload,
		Distribute:      distributeInt,
		UpdateTimestamp: 0,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Update, updateMessageContentData)
}

// ClearConversation 清除会话
func (m *MessageAdmin) ClearConversation(userId string, conversation pojos.Conversation) (*utilities.IMResult, error) {
	input := pojos.InputUserConversation{
		UserId:       userId,
		Conversation: conversation,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conversation_Delete, input)
}

// GetMessage 获取单条消息
func (m *MessageAdmin) GetMessage(messageUid int64) (*utilities.IMResult, error) {
	input := pojos.InputMessageUid{
		MessageUid: messageUid,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_GetOne, input)
}

// GetMessages 按用户和会话分页获取消息（仅专业版支持）
func (m *MessageAdmin) GetMessages(userId string, conversation pojos.Conversation, contentTypes []int,
	beforeUid int64, count int, newMsg bool) (*utilities.IMResult, error) {

	input := pojos.InputGetMessages{
		UserId:       userId,
		Conversation: conversation,
		ContentTypes: contentTypes,
		BeforeUid:    beforeUid,
		Count:        count,
		NewMsg:       newMsg,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_GetMessages, input)
}

// RecallBroadCastMessage 撤回广播消息
func (m *MessageAdmin) RecallBroadCastMessage(operator string, messageUid int64) (*utilities.IMResult, error) {
	messageData := pojos.RecallMessageData{
		Operator:   operator,
		MessageUid: messageUid,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_RecallBroadCast, messageData)
}

// RecallMultiCastMessage 撤回群发消息
func (m *MessageAdmin) RecallMultiCastMessage(operator string, messageUid int64,
	receivers []string) (*utilities.IMResult, error) {

	messageData := pojos.RecallMultiCastMessageData{
		Operator:   operator,
		MessageUid: messageUid,
		Receivers:  receivers,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_RecallMultiCast, messageData)
}

// DeleteBroadCastMessage 删除广播消息
func (m *MessageAdmin) DeleteBroadCastMessage(operator string, messageUid int64) (*utilities.IMResult, error) {
	messageData := pojos.RecallMessageData{
		Operator:   operator,
		MessageUid: messageUid,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_DeleteBroadCast, messageData)
}

// DeleteMultiCastMessage 删除群发消息
func (m *MessageAdmin) DeleteMultiCastMessage(operator string, messageUid int64,
	receivers []string) (*utilities.IMResult, error) {

	messageData := pojos.RecallMultiCastMessageData{
		Operator:   operator,
		MessageUid: messageUid,
		Receivers:  receivers,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_DeleteMultiCast, messageData)
}

// BroadcastMessage 广播消息
func (m *MessageAdmin) BroadcastMessage(sender string, line int,
	payload pojos.MessagePayload) (*utilities.IMResult, error) {

	messageData := pojos.BroadMessageData{
		Sender:  sender,
		Line:    line,
		Payload: payload,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Broadcast, messageData)
}

// MulticastMessage 群发消息
func (m *MessageAdmin) MulticastMessage(sender string, receivers []string, line int,
	payload pojos.MessagePayload) (*utilities.IMResult, error) {

	messageData := pojos.MulticastMessageData{
		Sender:  sender,
		Targets: receivers,
		Line:    line,
		Payload: payload,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Multicast, messageData)
}

// GetConversationReadTimestamp 获取会话已读时间戳
func (m *MessageAdmin) GetConversationReadTimestamp(userId string,
	conversation pojos.Conversation) (*utilities.IMResult, error) {

	input := pojos.InputGetConvReadTime{
		UserId:   userId,
		ConvType: conversation.Type,
		Target:   conversation.Target,
		Line:     conversation.Line,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_ConvRead, input)
}

// GetMessageDelivery 获取消息投递时间戳
func (m *MessageAdmin) GetMessageDelivery(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Delivery, input)
}

// ImportMessages 导入历史消息
// 只用在服务为正式使用之前，从别的IM服务进行导入历史消息。当导入时，只能部署一个节点，可以多线程导入。
// 当导入结束后，检查有没有异常日志，如果有异常日志需要解决后重新导入。下面所有参数必须有效才行，如果是群组消息，还需要先创建群组。
func (m *MessageAdmin) ImportMessages(messages []pojos.ImportMessage) (*utilities.IMResult, error) {
	messageData := pojos.ImportMessagesData{
		Messages: messages,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Import, messageData)
}
