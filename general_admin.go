package wfc

import (
	"github.com/wildfirechat/server-sdk-go/utilities"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// GeneralAdmin 通用管理类
type GeneralAdmin struct{}

// NewGeneralAdmin 创建通用管理实例
func NewGeneralAdmin() *GeneralAdmin {
	return &GeneralAdmin{}
}

// GetSystemSetting 获取系统设置
func (g *GeneralAdmin) GetSystemSetting(id int) (*utilities.IMResult, error) {
	input := pojos.SystemSettingPojo{
		Key: string(rune(id)),
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_System_Setting, input)
}

// SetSystemSetting 设置系统设置
func (g *GeneralAdmin) SetSystemSetting(id int, value, desc string) (*utilities.IMResult, error) {
	input := pojos.SystemSettingPojo{
		Key:   string(rune(id)),
		Value: value,
		Desc:  desc,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Put_System_Setting, input)
}

// HealthCheck 健康检查
func (g *GeneralAdmin) HealthCheck() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpGet(common.Health)
}

// SetUserSetting 设置用户设置
func (g *GeneralAdmin) SetUserSetting(userId string, scope int, key, value string) (*utilities.IMResult, error) {
	input := pojos.InputUserSetting{
		UserId: userId,
		Scope:  scope,
		Key:    key,
		Value:  value,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Put_Setting, input)
}

// GetUserSetting 获取用户设置
func (g *GeneralAdmin) GetUserSetting(userId string, scope int, key string) (*utilities.IMResult, error) {
	input := pojos.InputGetUserSetting{
		UserId: userId,
		Scope:  scope,
		Key:    key,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Setting, input)
}

// GetConversationFiles 获取会话文件列表（仅专业版支持）
func (g *GeneralAdmin) GetConversationFiles(conversationType int, target string, line, userId string, offset int, desc bool, count int) (*utilities.IMResult, error) {
	input := pojos.GetConversationFilesPojo{
		ConversationType: conversationType,
		Target:           target,
		Line:             0,
		UserId:           userId,
		Offset:           offset,
		Desc:             desc,
		Count:            count,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Conversation_Files, input)
}

// GetUserFiles 获取用户文件列表
func (g *GeneralAdmin) GetUserFiles(userId string, offset int, desc bool, count int) (*utilities.IMResult, error) {
	input := pojos.GetUserFilesPojo{
		UserId: userId,
		Offset: offset,
		Desc:   desc,
		Count:  count,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_User_Files, input)
}

// GetFile 根据消息ID获取文件信息
func (g *GeneralAdmin) GetFile(messageId int64) (*utilities.IMResult, error) {
	input := pojos.LongPojo{
		Value: messageId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Message_File, input)
}

// SetConversationTop 设置会话置顶
func (g *GeneralAdmin) SetConversationTop(userId string, conversationType int, target string, line int, isTop bool) (*utilities.IMResult, error) {
	key := string(rune(conversationType)) + "-" + string(rune(line)) + "-" + target
	value := "0"
	if isTop {
		value = "1"
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Put_Setting, pojos.InputUserSetting{
		UserId: userId,
		Scope:  3,
		Key:    key,
		Value:  value,
	})
}

// GetConversationTop 获取会话置顶状态
func (g *GeneralAdmin) GetConversationTop(userId string, conversationType int, target string, line int) (*utilities.IMResult, error) {
	key := string(rune(conversationType)) + "-" + string(rune(line)) + "-" + target
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.User_Get_Setting, pojos.InputGetUserSetting{
		UserId: userId,
		Scope:  3,
		Key:    key,
	})
}

// GetCustomer 获取客户信息
func (g *GeneralAdmin) GetCustomer() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.GET_CUSTOMER, nil)
}
