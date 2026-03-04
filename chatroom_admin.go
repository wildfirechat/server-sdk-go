package wfc

import (
	"github.com/wildfirechat/server-sdk-go/utilities"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// ChatroomAdmin 聊天室管理类
type ChatroomAdmin struct{}

// NewChatroomAdmin 创建聊天室管理实例
func NewChatroomAdmin() *ChatroomAdmin {
	return &ChatroomAdmin{}
}

// CreateChatroom 创建聊天室
func (c *ChatroomAdmin) CreateChatroom(chatroomId, title, desc, portrait, extra string, state int) (*utilities.IMResult, error) {
	chatroomInfo := map[string]interface{}{
		"chatroomId": chatroomId,
		"title":      title,
		"desc":       desc,
		"portrait":   portrait,
		"extra":      extra,
		"state":      state,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_Chatroom, chatroomInfo)
}

// GetChatroomInfo 获取聊天室信息
func (c *ChatroomAdmin) GetChatroomInfo(chatroomId string) (*utilities.IMResult, error) {
	input := pojos.InputChatroomId{
		ChatroomId: chatroomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_Info, input)
}

// GetChatroomMembers 获取聊天室成员列表
func (c *ChatroomAdmin) GetChatroomMembers(chatroomId string) (*utilities.IMResult, error) {
	input := pojos.InputChatroomId{
		ChatroomId: chatroomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_GetMembers, input)
}

// DestroyChatroom 销毁聊天室
func (c *ChatroomAdmin) DestroyChatroom(chatroomId string) (*utilities.IMResult, error) {
	input := pojos.InputChatroomId{
		ChatroomId: chatroomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_Destroy, input)
}

// GetUserChatroom 获取用户的聊天室
func (c *ChatroomAdmin) GetUserChatroom(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_GetUserChatroom, input)
}

// SetChatroomBlacklist 设置聊天室黑名单
func (c *ChatroomAdmin) SetChatroomBlacklist(chatroomId, userId string, status int) (*utilities.IMResult, error) {
	input := pojos.InputSetChatroomBlacklist{
		ChatroomId: chatroomId,
		UserId:     userId,
		Status:     status,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_SetBlacklist, input)
}

// GetChatroomBlacklist 获取聊天室黑名单
func (c *ChatroomAdmin) GetChatroomBlacklist(chatroomId string) (*utilities.IMResult, error) {
	input := pojos.InputChatroomId{
		ChatroomId: chatroomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_GetBlacklist, input)
}

// SetChatroomManager 设置聊天室管理员
func (c *ChatroomAdmin) SetChatroomManager(chatroomId, userId string, status int) (*utilities.IMResult, error) {
	input := pojos.InputSetChatroomManager{
		ChatroomId: chatroomId,
		UserId:     userId,
		Status:     status,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_SetManager, input)
}

// GetChatroomManagerList 获取聊天室管理员列表
func (c *ChatroomAdmin) GetChatroomManagerList(chatroomId string) (*utilities.IMResult, error) {
	input := pojos.InputChatroomId{
		ChatroomId: chatroomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_GetManagerList, input)
}

// SetChatroomMute 设置聊天室全员禁言
func (c *ChatroomAdmin) SetChatroomMute(chatroomId string, mute bool) (*utilities.IMResult, error) {
	muteValue := 0
	if mute {
		muteValue = 1
	}
	input := map[string]interface{}{
		"chatroomId": chatroomId,
		"mute":       muteValue,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Chatroom_MuteAll, input)
}
