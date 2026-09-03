package wfc

import (
	"io"

	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// ChannelServiceApi 频道服务端 API
type ChannelServiceApi struct {
	channelId string
	secret    string
	utils     *utilities.ChannelHttpUtils
}

// NewChannelServiceApi 创建频道服务端 API 实例
// imUrl: IM 服务地址，如 "http://localhost"
// channelId: 频道 ID
// secret: 频道密钥
func NewChannelServiceApi(imUrl, channelId, secret string) *ChannelServiceApi {
	return &ChannelServiceApi{
		channelId: channelId,
		secret:    secret,
		utils:     utilities.NewChannelHttpUtils(imUrl, channelId, secret),
	}
}

// Close 释放资源，实现 io.Closer 接口
func (c *ChannelServiceApi) Close() error {
	c.utils.Close()
	return nil
}

// GetChannelId 获取频道 ID
func (c *ChannelServiceApi) GetChannelId() string {
	return c.channelId
}

// Subscribe 订阅频道
func (c *ChannelServiceApi) Subscribe(userId string) (*utilities.IMResult, error) {
	input := map[string]interface{}{
		"target":    userId,
		"subscribe": 1, // 1=订阅
	}
	return c.utils.HttpJsonPost(common.Channel_Subscribe, input)
}

// Unsubscribe 取消订阅频道
// 与Java SDK一致，使用 Channel_Subscribe 路径并通过 subscribe=0 表示取消订阅
func (c *ChannelServiceApi) Unsubscribe(userId string) (*utilities.IMResult, error) {
	input := map[string]interface{}{
		"target":    userId,
		"subscribe": 0, // 0=取消订阅
	}
	return c.utils.HttpJsonPost(common.Channel_Subscribe, input)
}

// GetSubscriberList 获取订阅者列表
func (c *ChannelServiceApi) GetSubscriberList() (*utilities.IMResult, error) {
	return c.utils.HttpJsonPost(common.Channel_Subscriber_List, nil)
}

// IsSubscriber 检查用户是否已订阅
func (c *ChannelServiceApi) IsSubscriber(userId string) (*utilities.IMResult, error) {
	input := map[string]string{
		"userId": userId,
	}
	return c.utils.HttpJsonPost(common.Channel_Is_Subscriber, input)
}

// GetUserInfo 获取用户信息
func (c *ChannelServiceApi) GetUserInfo(userId string) (*utilities.IMResult, error) {
	input := pojos.InputGetUserInfo{
		UserId: userId,
	}
	return c.utils.HttpJsonPost(common.Channel_User_Info, input)
}

// GetUserInfoByName 根据用户名获取用户信息
func (c *ChannelServiceApi) GetUserInfoByName(userName string) (*utilities.IMResult, error) {
	input := pojos.InputGetUserInfo{
		Name: userName,
	}
	return c.utils.HttpJsonPost(common.Channel_User_Info, input)
}

// GetUserInfoByMobile 根据手机号获取用户信息
func (c *ChannelServiceApi) GetUserInfoByMobile(mobile string) (*utilities.IMResult, error) {
	input := pojos.InputGetUserInfo{
		Mobile: mobile,
	}
	return c.utils.HttpJsonPost(common.Channel_User_Info, input)
}

// SendMessage 发送消息给订阅者
func (c *ChannelServiceApi) SendMessage(line int, targets []string, payload pojos.MessagePayload) (*utilities.IMResult, error) {
	input := map[string]interface{}{
		"line":    line,
		"targets": targets,
		"payload": payload,
	}
	return c.utils.HttpJsonPost(common.Channel_Send_Message, input)
}

// RecallMessage 撤回消息
func (c *ChannelServiceApi) RecallMessage(messageUid int64) (*utilities.IMResult, error) {
	input := pojos.RecallMessageData{
		MessageUid: messageUid,
	}
	return c.utils.HttpJsonPost(common.Channel_Msg_Recall, input)
}

// RepublishMessage 重新发布消息
func (c *ChannelServiceApi) RepublishMessage(messageUid int64, targets []string) (*utilities.IMResult, error) {
	input := pojos.RepublishChannelMessageData{
		MessageId: messageUid,
		Targets:   targets,
	}
	return c.utils.HttpJsonPost(common.Channel_Msg_Republish, input)
}

// ModifyChannelInfo 修改频道信息
func (c *ChannelServiceApi) ModifyChannelInfo(infoType int, value string) (*utilities.IMResult, error) {
	input := map[string]interface{}{
		"type":  infoType,
		"value": value,
	}
	return c.utils.HttpJsonPost(common.Channel_Update_Profile, input)
}

// ModifyChannelMenu 修改频道菜单
func (c *ChannelServiceApi) ModifyChannelMenu(menus string) (*utilities.IMResult, error) {
	input := map[string]interface{}{
		"type":  1001, // ModifyChannelMenu type
		"value": menus,
	}
	return c.utils.HttpJsonPost(common.Channel_Update_Profile, input)
}

// GetChannelInfo 获取频道信息
func (c *ChannelServiceApi) GetChannelInfo() (*utilities.IMResult, error) {
	return c.utils.HttpJsonPost(common.Channel_Get_Profile, nil)
}

// GetApplicationSignature 获取应用签名
func (c *ChannelServiceApi) GetApplicationSignature() *pojos.OutputApplicationConfigData {
	return c.utils.GetApplicationSignature()
}

// ApplicationGetUserInfo 通过应用授权码获取用户信息
func (c *ChannelServiceApi) ApplicationGetUserInfo(authCode string) (*utilities.IMResult, error) {
	input := pojos.InputApplicationGetUserInfo{
		AuthCode: authCode,
	}
	return c.utils.HttpJsonPost(common.Channel_Application_Get_UserInfo, input)
}

// 确保 ChannelServiceApi 实现了 io.Closer 接口
var _ io.Closer = (*ChannelServiceApi)(nil)
