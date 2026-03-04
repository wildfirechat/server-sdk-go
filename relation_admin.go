package wfc

import (
	"github.com/wildfirechat/server-sdk-go/utilities"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// RelationAdmin 关系管理类
type RelationAdmin struct{}

// NewRelationAdmin 创建关系管理实例
func NewRelationAdmin() *RelationAdmin {
	return &RelationAdmin{}
}

// SendFriendRequest 发送好友请求
func (r *RelationAdmin) SendFriendRequest(userId, friendUid, reason string, force bool) (*utilities.IMResult, error) {
	input := pojos.InputSendFriendRequest{
		UserId:    userId,
		FriendUid: friendUid,
		Reason:    reason,
		Force:     force,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Send_Request, input)
}

// GetFriendList 获取好友列表
func (r *RelationAdmin) GetFriendList(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Get_List, input)
}

// SetUserFriend 设置好友关系（添加或删除好友）
func (r *RelationAdmin) SetUserFriend(userId, friendUid string, isFriend bool, extra string) (*utilities.IMResult, error) {
	// 历史遗留问题，在IM数据库中0是好友，1是好友被删除
	status := 1
	if isFriend {
		status = 0
	}
	input := pojos.InputUpdateFriendRequest{
		UserId:    userId,
		FriendUid: friendUid,
		Status:    status,
		Extra:     extra,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Update_Status, input)
}

// GetUserBlacklist 获取用户黑名单列表
func (r *RelationAdmin) GetUserBlacklist(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Blacklist_Get_List, input)
}

// SetUserBlacklist 设置用户黑名单
func (r *RelationAdmin) SetUserBlacklist(userId, friendUid string, isBlacklisted bool) (*utilities.IMResult, error) {
	// status: 2 = 加入黑名单, 1 = 移出黑名单
	status := 1
	if isBlacklisted {
		status = 2
	}
	input := pojos.InputSetUserBlacklist{
		UserId:    userId,
		TargetUid: friendUid,
		Status:    status,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Blacklist_Update_Status, input)
}

// UpdateFriendAlias 更新好友别名
func (r *RelationAdmin) UpdateFriendAlias(operator, targetId, alias string) (*utilities.IMResult, error) {
	input := pojos.InputUpdateFriendAlias{
		Operator: operator,
		TargetId: targetId,
		Alias:    alias,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Set_Alias, input)
}

// GetFriendAlias 获取好友别名
func (r *RelationAdmin) GetFriendAlias(operator, targetId string) (*utilities.IMResult, error) {
	input := pojos.InputGetFriendAlias{
		Operator: operator,
		TargetId: targetId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Get_Alias, input)
}

// UpdateFriendExtra 更新好友额外信息
func (r *RelationAdmin) UpdateFriendExtra(operator, targetId, extra string) (*utilities.IMResult, error) {
	input := pojos.InputUpdateFriendExtra{
		Operator: operator,
		TargetId: targetId,
		Extra:    extra,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Friend_Set_Extra, input)
}

// GetRelation 获取好友关系详情
func (r *RelationAdmin) GetRelation(userId, targetId string) (*utilities.IMResult, error) {
	pojo := pojos.StringPairPojo{
		First:  userId,
		Second: targetId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Relation_Get, pojo)
}
