package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// MeshAdmin Mesh服务管理类
type MeshAdmin struct{}

// NewMeshAdmin 创建Mesh服务管理实例
func NewMeshAdmin() *MeshAdmin {
	return &MeshAdmin{}
}

// CreateDomain 创建域
func (m *MeshAdmin) CreateDomain(domainInfo pojos.InputOutputDomainInfo) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_Domain, domainInfo)
}

// GetDomain 获取域信息
func (m *MeshAdmin) GetDomain(domainId string) (*utilities.IMResult, error) {
	input := pojos.InputStringValue{
		Value: domainId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Domain, input)
}

// DeleteDomain 删除域
func (m *MeshAdmin) DeleteDomain(domainId string) (*utilities.IMResult, error) {
	input := pojos.InputStringValue{
		Value: domainId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Destroy_Domain, input)
}

// GetAllDomain 获取所有域列表
func (m *MeshAdmin) GetAllDomain() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.List_Domain, nil)
}

// GetBatchUserInfos 批量获取用户信息
func (m *MeshAdmin) GetBatchUserInfos(userIds []string) (*utilities.IMResult, error) {
	input := pojos.OutputStringList{
		List: userIds,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Batch_Get_Infos, input)
}

// SearchUser 搜索用户
func (m *MeshAdmin) SearchUser(keyword string, searchType, userType, page int) (*utilities.IMResult, error) {
	input := pojos.PojoSearchUserReq{
		Keyword:   keyword,
		SearchType: searchType,
		UserType:  userType,
		Page:     page,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Search_User, input)
}

// SendFriendRequest 发送跨域好友请求
func (m *MeshAdmin) SendFriendRequest(userId, targetId, reason string) (*utilities.IMResult, error) {
	input := pojos.InputAddFriendRequest{
		UserId:    userId,
		FriendUid: targetId,
		Reason:    reason,
		Force:    false,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Send_Request, input)
}

// HandleFriendRequest 处理跨域好友请求
func (m *MeshAdmin) HandleFriendRequest(userId, targetId string, status int) (*utilities.IMResult, error) {
	input := pojos.InputHandleFriendRequest{
		UserId:    userId,
		FriendUid: targetId,
		Status:    status,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Handle_Friend_Send_Request, input)
}

// SendMessage 发送跨域消息
func (m *MeshAdmin) SendMessage(sender string, conversation pojos.Conversation, payload pojos.MessagePayload, toUsers []string) (*utilities.IMResult, error) {
	messageData := pojos.SendMessageData{
		Sender:      sender,
		Conv:        conversation,
		Payload:     payload,
		ToUsers:     toUsers,
		UserMessage: true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Send, messageData)
}

// PublishMessage 发布跨域消息
func (m *MeshAdmin) PublishMessage(messageData pojos.SendMessageData, receivers []string, messageId int64) (*utilities.IMResult, error) {
	input := pojos.PojoPublishMessageReq{
		MessageData: messageData,
		Receivers:   receivers,
		MessageId:   messageId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Publish, input)
}

// RecallMessage 撤回跨域消息
func (m *MeshAdmin) RecallMessage(operator string, messageId int64) (*utilities.IMResult, error) {
	input := pojos.RecallMessageData{
		Operator:   operator,
		MessageUid: messageId,
		UserRecall: true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Recall, input)
}

// UpdateMessageContent 更新跨域消息内容
func (m *MeshAdmin) UpdateMessageContent(operator string, messageUid int64, payload pojos.MessagePayload, distribute bool) (*utilities.IMResult, error) {
	distributeInt := 0
	if distribute {
		distributeInt = 1
	}
	input := pojos.UpdateMessageContentData{
		Operator:        operator,
		MessageUid:      messageUid,
		Payload:         payload,
		Distribute:      distributeInt,
		UpdateTimestamp: 0,
		MeshLocal:       1,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Msg_Update, input)
}

// SyncGroup 同步跨域群组
func (m *MeshAdmin) SyncGroup(groupInfo pojos.PojoGroupInfo, members []pojos.PojoGroupMember) (*utilities.IMResult, error) {
	pojoGroup := pojos.PojoGroup{
		GroupInfo: groupInfo,
		Members:   members,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Sync_Group, pojoGroup)
}

// GetGroupInfo 获取跨域群组信息
func (m *MeshAdmin) GetGroupInfo(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Get_Info, input)
}

// GetGroupMembers 获取跨域群组成员列表
func (m *MeshAdmin) GetGroupMembers(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_List, input)
}

// AddGroupMembers 添加跨域群组成员
func (m *MeshAdmin) AddGroupMembers(operator, groupId string, groupMembers []pojos.PojoGroupMember, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputAddGroupMember{
		GroupId:       groupId,
		Members:       groupMembers,
		Operator:      operator,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Add, input)
}

// AddJoinGroupRequest 添加跨域加群申请
func (m *MeshAdmin) AddJoinGroupRequest(operator, groupId string, userIds []string, reason, extra string) (*utilities.IMResult, error) {
	input := pojos.PojoAddJoinGroupRequest{
		Operator: operator,
		GroupId:  groupId,
		UserIds:  userIds,
		Reason:   reason,
		Extra:    extra,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Join_Request_Add, input)
}

// BatchGroupInfos 批量获取跨域群组信息
func (m *MeshAdmin) BatchGroupInfos(groupIds []string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Batch_Info, groupIds)
}

// QuitGroup 退出跨域群组
func (m *MeshAdmin) QuitGroup(operator, groupId string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputQuitGroup{
		GroupId:       groupId,
		Operator:      operator,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Quit, input)
}

// DismissGroup 解散跨域群组
func (m *MeshAdmin) DismissGroup(operator, groupId string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputDismissGroup{
		Operator:      operator,
		GroupId:       groupId,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Dismiss, input)
}

// KickoffGroupMembers 踢出跨域群组成员
func (m *MeshAdmin) KickoffGroupMembers(operator, groupId string, groupMemberIds []string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputKickoffGroupMember{
		GroupId:       groupId,
		Members:       groupMemberIds,
		Operator:      operator,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Kickoff, input)
}

// TransferGroup 转让跨域群组
func (m *MeshAdmin) TransferGroup(operator, groupId, newOwner string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputTransferGroup{
		GroupId:       groupId,
		NewOwner:      newOwner,
		Operator:      operator,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Transfer, input)
}

// ModifyGroupInfo 修改跨域群组信息
func (m *MeshAdmin) ModifyGroupInfo(operator, groupId string, modifyType int, value string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	input := pojos.InputModifyGroupInfo{
		GroupId:       groupId,
		Operator:      operator,
		ToLines:       toLines,
		Type:          modifyType,
		Value:         value,
		NotifyMessage: notifyMessage,
		MeshMessage:   true,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Modify_Info, input)
}

// UserConferenceRequest 用户会议请求
func (m *MeshAdmin) UserConferenceRequest(clientId, fromUser, request string, sessionId int64, roomId, data string, advanced bool) (*utilities.IMResult, error) {
	input := pojos.PojoUserConferenceRequest{
		ClientId:  clientId,
		FromUser:  fromUser,
		Request:   request,
		SessionId: sessionId,
		RoomId:    roomId,
		Data:      data,
		Advanced:  advanced,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_User_Request, input)
}

// UserConferenceEvent 用户会议事件
func (m *MeshAdmin) UserConferenceEvent(data, userId, clientId string, isRobot bool) (*utilities.IMResult, error) {
	input := pojos.PojoUserConferenceEvent{
		Data:     data,
		UserId:   userId,
		ClientId: clientId,
		IsRobot:  isRobot,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_User_Event, input)
}

// PingDomain Ping域
func (m *MeshAdmin) PingDomain(domainId string) (*utilities.IMResult, error) {
	input := pojos.PojoDomainPingRequest{
		DomainId: domainId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Ping_Domain, input)
}
