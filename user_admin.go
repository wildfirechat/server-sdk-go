package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// UserAdmin 用户管理类 - 使用通用结果类型
type UserAdmin struct{}

// NewUserAdmin 创建用户管理实例
func NewUserAdmin() *UserAdmin {
	return &UserAdmin{}
}

// GetUserByName 根据用户名获取用户信息
func (u *UserAdmin) GetUserByName(name string) (*utilities.IMResult, error) {
	return u.GetUserByNameWithDeleted(name, false)
}

// GetUserByNameWithDeleted 根据用户名获取用户信息（可包含已删除用户）
func (u *UserAdmin) GetUserByNameWithDeleted(name string, includeDeleted bool) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		Name:           name,
		IncludeDeleted: includeDeleted,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Info, getUserInfo)
}

// GetUserByUserId 根据用户ID获取用户信息
func (u *UserAdmin) GetUserByUserId(userId string) (*utilities.IMResult, error) {
	return u.GetUserByUserIdWithDeleted(userId, false)
}

// GetUserByUserIdWithDeleted 根据用户ID获取用户信息（可包含已删除用户）
func (u *UserAdmin) GetUserByUserIdWithDeleted(userId string, includeDeleted bool) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		UserId:         userId,
		IncludeDeleted: includeDeleted,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Info, getUserInfo)
}

// GetUserByMobile 根据手机号获取用户信息
func (u *UserAdmin) GetUserByMobile(mobile string) (*utilities.IMResult, error) {
	return u.GetUserByMobileWithDeleted(mobile, false)
}

// GetUserByMobileWithDeleted 根据手机号获取用户信息（可包含已删除用户）
func (u *UserAdmin) GetUserByMobileWithDeleted(mobile string, includeDeleted bool) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		Mobile:         mobile,
		IncludeDeleted: includeDeleted,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Info, getUserInfo)
}

// GetUserByEmail 根据邮箱获取用户信息
func (u *UserAdmin) GetUserByEmail(email string) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Email_Info, email)
}

// GetAllUsers 获取所有用户列表（分页）
func (u *UserAdmin) GetAllUsers(count, offset int) (*utilities.IMResult, error) {
	input := pojos.InputGetUserList{
		Count:  count,
		Offset: offset,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_All, input)
}

// GetBatchUsers 批量获取用户信息
func (u *UserAdmin) GetBatchUsers(userIds []string) (*utilities.IMResult, error) {
	input := pojos.InputStringList{
		List: userIds,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Batch_Get_Infos, input)
}

// CreateUser 创建用户
func (u *UserAdmin) CreateUser(user pojos.InputOutputUserInfo) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_User, user)
}

// UpdateUserInfo 更新用户信息
func (u *UserAdmin) UpdateUserInfo(user pojos.InputOutputUserInfo, flag int) (*utilities.IMResult, error) {
	updateUserInfo := pojos.InputUpdateUserInfo{
		Flag:     flag,
		UserInfo: user,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Update_User, updateUserInfo)
}

// CreateRobot 创建机器人
func (u *UserAdmin) CreateRobot(robot pojos.InputCreateRobot) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_Robot, robot)
}

// DestroyRobot 销毁机器人
func (u *UserAdmin) DestroyRobot(userId string) (*utilities.IMResult, error) {
	input := pojos.InputDestroyUser{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Destroy_User, input)
}

// GetRobotInfo 获取机器人信息
func (u *UserAdmin) GetRobotInfo(robotId string) (*utilities.IMResult, error) {
	input := pojos.InputRobotId{
		RobotId: robotId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Robot_Info, input)
}

// GetUserRobots 获取用户的机器人列表
func (u *UserAdmin) GetUserRobots(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_User_Robots, input)
}

// GetUserToken 获取用户的IM Token
func (u *UserAdmin) GetUserToken(userId, clientId string, platform int) (*utilities.IMResult, error) {
	getToken := pojos.InputGetToken{
		UserId:   userId,
		ClientId: clientId,
		Platform: platform,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Token, getToken)
}

// UpdateUserBlockStatus 更新用户封禁状态
func (u *UserAdmin) UpdateUserBlockStatus(userId string, block int) (*utilities.IMResult, error) {
	blockStatus := pojos.InputOutputUserBlockStatus{
		UserId: userId,
		Status: block,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Update_Block_Status, blockStatus)
}

// CheckUserBlockStatus 检查用户封禁状态
func (u *UserAdmin) CheckUserBlockStatus(userId string) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Check_Block_Status, getUserInfo)
}

// GetBlockedList 获取被封禁用户列表
func (u *UserAdmin) GetBlockedList() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Blocked_List, nil)
}

// CheckUserOnlineStatus 检查用户在线状态
func (u *UserAdmin) CheckUserOnlineStatus(userId string) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Online_Status, getUserInfo)
}

// KickoffUserClient 强迫用户下线
func (u *UserAdmin) KickoffUserClient(userId, clientId string) (*utilities.IMResult, error) {
	pojo := pojos.StringPairPojo{
		First:  userId,
		Second: clientId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Kickoff_Client, pojo)
}

// DestroyUser 销毁用户
func (u *UserAdmin) DestroyUser(userId string) (*utilities.IMResult, error) {
	input := pojos.InputDestroyUser{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Destroy_User, input)
}

// CreateOrUpdateDevice 创建或更新设备信息
func (u *UserAdmin) CreateOrUpdateDevice(device pojos.InputCreateDevice) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.CreateOrUpdate_Device, device)
}

// GetDevice 获取设备信息
func (u *UserAdmin) GetDevice(deviceId string) (*utilities.IMResult, error) {
	input := pojos.InputDeviceId{
		DeviceId: deviceId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Device, input)
}

// GetUserDevices 获取用户的设备列表
func (u *UserAdmin) GetUserDevices(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_User_Devices, input)
}

// GetOnlineUserCount 获取在线用户数量
func (u *UserAdmin) GetOnlineUserCount() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Online_Count, nil)
}

// GetOnlineUser 获取在线用户列表
func (u *UserAdmin) GetOnlineUser(nodeId, offset, count int) (*utilities.IMResult, error) {
	request := pojos.GetOnlineUserRequest{
		NodeId: nodeId,
		Offset: offset,
		Count:  count,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Online_List, request)
}

// ApplicationGetUserInfo 通过应用授权码获取用户信息
func (u *UserAdmin) ApplicationGetUserInfo(authCode string) (*utilities.IMResult, error) {
	input := pojos.InputApplicationGetUserInfo{
		AuthCode: authCode,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Application_Get_UserInfo, input)
}

// GetUserSession 获取用户会话信息
func (u *UserAdmin) GetUserSession(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Session_List, input)
}

// GetAllRobots 获取所有机器人列表（分页）
func (u *UserAdmin) GetAllRobots(count, offset int) (*utilities.IMResult, error) {
	input := pojos.InputGetUserList{
		Count:  count,
		Offset: offset,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_All_Robots, input)
}

// GetUsersByMobile 根据手机号获取用户信息列表
// 手机号不要求唯一，如果业务系统不限制电话号码唯一，可能一个号码有多个用户，此方法返回所有匹配的用户
func (u *UserAdmin) GetUsersByMobile(mobile string, includeDeleted bool) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		Mobile:         mobile,
		IncludeDeleted: includeDeleted,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_By_Mobile, getUserInfo)
}

// GetUserUnreadCount 获取用户未读数
// 只有专业版IM服务支持，未读数不是很准确，只能表示一个大概
func (u *UserAdmin) GetUserUnreadCount(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Unread_count, input)
}
