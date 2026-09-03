package wfc

import (
	"fmt"

	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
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

// GetPresignedUploadUrl 获取预签名上传地址
// 上传成功后返回文件的下载地址等信息
func (g *GeneralAdmin) GetPresignedUploadUrl(fileName string, mediaType int, contentType string) (*utilities.IMResult, error) {
	requestPojo := pojos.InputGetPresignedUploadUrl{
		FileName:    fileName,
		MediaType:   mediaType,
		ContentType: contentType,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Presigned_Upload_Url, requestPojo)
}

// UploadFile 上传文件（默认按普通文件类型上传）
// 流程：先调用GetPresignedUploadUrl获取预签名上传地址，然后直接上传文件。
//
// 参数:
//   - filePath: 要上传的文件路径
//
// 返回: 上传结果，包含下载地址
func (g *GeneralAdmin) UploadFile(filePath string) (*utilities.IMResult, error) {
	return g.UploadFileWithOptions(filePath, MessageMediaTypeFile, "")
}

// UploadFileWithOptions 上传文件（指定媒体类型和Content-Type）
// 如果contentType为空，将根据文件名自动识别。
//
// 参数:
//   - filePath: 要上传的文件路径
//   - mediaType: 媒体类型，参考 ProtoConstants.MessageMediaType
//   - contentType: 文件Content-Type，例如 "image/jpeg", "application/octet-stream" 等
//
// 返回: 上传结果，包含下载地址
func (g *GeneralAdmin) UploadFileWithOptions(filePath string, mediaType int, contentType string) (*utilities.IMResult, error) {
	if filePath == "" {
		return nil, fmt.Errorf("文件路径不能为空")
	}
	fileName := filepathBase(filePath)
	data, err := osReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}
	return g.UploadFileDataWithOptions(data, fileName, mediaType, contentType)
}

// UploadFileData 上传文件内容（默认按普通文件类型上传）
// fileName 为文件名，用于确定Content-Type及对象存储中的文件名
func (g *GeneralAdmin) UploadFileData(data []byte, fileName string) (*utilities.IMResult, error) {
	return g.UploadFileDataWithOptions(data, fileName, MessageMediaTypeFile, "")
}

// UploadFileDataWithOptions 上传文件内容（指定媒体类型和Content-Type）
// fileName 为文件名，用于确定Content-Type及对象存储中的文件名
func (g *GeneralAdmin) UploadFileDataWithOptions(data []byte, fileName string, mediaType int, contentType string) (*utilities.IMResult, error) {
	return doUploadFile(data, fileName, mediaType, contentType, g.GetPresignedUploadUrl)
}
