package wfc

import (
	"github.com/wildfirechat/server-sdk-go/utilities"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// GroupAdmin 群组管理类
type GroupAdmin struct{}

// NewGroupAdmin 创建群组管理实例
func NewGroupAdmin() *GroupAdmin {
	return &GroupAdmin{}
}

// CreateGroup 创建群组
func (g *GroupAdmin) CreateGroup(operator string, groupInfo pojos.PojoGroupInfo, members []pojos.PojoGroupMember, 
	memberExtra string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	pojoGroup := pojos.PojoGroup{
		GroupInfo: groupInfo,
		Members:   members,
	}
	
	createGroup := pojos.InputCreateGroup{
		Operator:      operator,
		Group:         pojoGroup,
		MemberExtra:   memberExtra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_Group, createGroup)
}

// GetGroupInfo 获取群组信息
func (g *GroupAdmin) GetGroupInfo(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Get_Info, input)
}

// BatchGroupInfos 批量获取群组信息
func (g *GroupAdmin) BatchGroupInfos(groupIds []string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Batch_Info, groupIds)
}

// DismissGroup 解散群组
func (g *GroupAdmin) DismissGroup(operator, groupId string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	dismissGroup := pojos.InputDismissGroup{
		Operator:      operator,
		GroupId:       groupId,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Dismiss, dismissGroup)
}

// TransferGroup 转让群组
func (g *GroupAdmin) TransferGroup(operator, groupId, newOwner string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	transferGroup := pojos.InputTransferGroup{
		Operator:      operator,
		GroupId:       groupId,
		NewOwner:      newOwner,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Transfer, transferGroup)
}

// ModifyGroupInfo 修改群组信息
func (g *GroupAdmin) ModifyGroupInfo(operator, groupId string, modifyType int, value string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	modifyGroupInfo := pojos.InputModifyGroupInfo{
		Operator:      operator,
		GroupId:       groupId,
		Type:          modifyType,
		Value:         value,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Modify_Info, modifyGroupInfo)
}

// GetGroupMembers 获取群组成员列表
func (g *GroupAdmin) GetGroupMembers(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_List, input)
}

// GetGroupMember 获取群组成员信息
func (g *GroupAdmin) GetGroupMember(groupId, memberId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroupMember{
		GroupId:  groupId,
		MemberId: memberId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Get, input)
}

// AddGroupMembers 添加群组成员
func (g *GroupAdmin) AddGroupMembers(operator, groupId string, groupMembers []pojos.PojoGroupMember, 
	memberExtra string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	addGroupMember := pojos.InputAddGroupMember{
		Operator:      operator,
		GroupId:       groupId,
		Members:       groupMembers,
		MemberExtra:   memberExtra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Add, addGroupMember)
}

// SetGroupManager 设置或取消群组管理员
func (g *GroupAdmin) SetGroupManager(operator, groupId string, groupMemberIds []string, 
	isManager bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	addGroupMember := pojos.InputSetGroupManager{
		Operator:      operator,
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isManager,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Set_Manager, addGroupMember)
}

// MuteGroupMember 禁言或解禁群组成员
func (g *GroupAdmin) MuteGroupMember(operator, groupId string, groupMemberIds []string, 
	isMute bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	muteGroupMember := pojos.InputMuteGroupMember{
		Operator:      operator,
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isMute,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Mute_Member, muteGroupMember)
}

// AllowGroupMember 允许或禁止群组成员发言
func (g *GroupAdmin) AllowGroupMember(operator, groupId string, groupMemberIds []string, 
	isAllow bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	allowGroupMember := pojos.InputMuteGroupMember{
		Operator:      operator,
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isAllow,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Allow_Member, allowGroupMember)
}

// KickoffGroupMembers 踢出群组成员
func (g *GroupAdmin) KickoffGroupMembers(operator, groupId string, groupMemberIds []string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	kickoffGroupMember := pojos.InputKickoffGroupMember{
		Operator:      operator,
		GroupId:       groupId,
		Members:       groupMemberIds,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Kickoff, kickoffGroupMember)
}

// QuitGroup 退出群组
func (g *GroupAdmin) QuitGroup(operator, groupId string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	quitGroup := pojos.InputQuitGroup{
		Operator:      operator,
		GroupId:       groupId,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Member_Quit, quitGroup)
}

// SetGroupMemberAlias 设置群组成员别名
func (g *GroupAdmin) SetGroupMemberAlias(operator, groupId, memberId, alias string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	input := pojos.InputSetGroupMemberAlias{
		Operator:      operator,
		GroupId:       groupId,
		MemberId:      memberId,
		Alias:         alias,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Set_Member_Alias, input)
}

// SetGroupMemberExtra 设置群组成员额外信息
func (g *GroupAdmin) SetGroupMemberExtra(operator, groupId, memberId, extra string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	input := pojos.InputSetGroupMemberExtra{
		Operator:      operator,
		GroupId:       groupId,
		MemberId:      memberId,
		Extra:         extra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Group_Set_Member_Extra, input)
}

// GetUserGroups 获取用户的群组列表
func (g *GroupAdmin) GetUserGroups(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_User_Groups, input)
}

// GetUserGroupsByType 根据成员类型获取用户的群组列表
func (g *GroupAdmin) GetUserGroupsByType(userId string, groupMemberTypes []int) (*utilities.IMResult, error) {
	input := pojos.InputGetUserGroupByType{
		UserId:            userId,
		GroupMemberTypes: groupMemberTypes,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_User_Groups_By_Type, input)
}

// GetCommonGroups 获取两个用户的共同群组
func (g *GroupAdmin) GetCommonGroups(user1, user2 string) (*utilities.IMResult, error) {
	pojo := pojos.StringPairPojo{
		First:  user1,
		Second: user2,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Common_Groups, pojo)
}

// SetGroupRemark 设置群组备注（用户个性化设置）
func (g *GroupAdmin) SetGroupRemark(userId, groupId, remark string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Put_Setting, pojos.InputUserSetting{
		UserId: userId,
		Scope:  26,
		Key:    groupId,
		Value:  remark,
	})
}

// GetGroupRemark 获取群组备注（用户个性化设置）
func (g *GroupAdmin) GetGroupRemark(userId, groupId string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Setting, pojos.InputGetUserSetting{
		UserId: userId,
		Scope:  26,
		Key:    groupId,
	})
}

// SetFavGroup 设置群组是否收藏（用户个性化设置）
func (g *GroupAdmin) SetFavGroup(userId, groupId string, fav bool) (*utilities.IMResult, error) {
	value := "0"
	if fav {
		value = "1"
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Put_Setting, pojos.InputUserSetting{
		UserId: userId,
		Scope:  6,
		Key:    groupId,
		Value:  value,
	})
}

// IsFavGroup 检查群组是否收藏（用户个性化设置）
func (g *GroupAdmin) IsFavGroup(userId, groupId string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Setting, pojos.InputGetUserSetting{
		UserId: userId,
		Scope:  6,
		Key:    groupId,
	})
}
