package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// ChannelAdmin 频道管理类
type ChannelAdmin struct{}

// NewChannelAdmin 创建频道管理实例
func NewChannelAdmin() *ChannelAdmin {
	return &ChannelAdmin{}
}

// CreateChannel 创建频道
func (c *ChannelAdmin) CreateChannel(input pojos.InputCreateChannel) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Create_Channel, input)
}

// GetChannelInfo 获取频道信息
func (c *ChannelAdmin) GetChannelInfo(channelId string) (*utilities.IMResult, error) {
	input := pojos.InputChannelId{
		ChannelId: channelId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Get_Channel_Info, input)
}

// SubscribeChannel 关注频道
func (c *ChannelAdmin) SubscribeChannel(channelId, userId string) (*utilities.IMResult, error) {
	pojo := pojos.InputSubscribeChannel{
		ChannelId: channelId,
		UserId:    userId,
		Subscribe: 1,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Subscribe_Channel, pojo)
}

// UnsubscribeChannel 取消关注频道
func (c *ChannelAdmin) UnsubscribeChannel(channelId, userId string) (*utilities.IMResult, error) {
	pojo := pojos.InputSubscribeChannel{
		ChannelId: channelId,
		UserId:    userId,
		Subscribe: 0,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Subscribe_Channel, pojo)
}

// IsUserSubscribedChannel 检查用户是否已关注频道
func (c *ChannelAdmin) IsUserSubscribedChannel(userId, channelId string) (*utilities.IMResult, error) {
	pojo := pojos.InputSubscribeChannel{
		ChannelId: channelId,
		UserId:    userId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Check_User_Subscribe_Channel, pojo)
}

// CheckUserSubscribeChannel 检查用户是否已关注频道（与Java SDK命名一致）
func (c *ChannelAdmin) CheckUserSubscribeChannel(userId, channelId string) (*utilities.IMResult, error) {
	return c.IsUserSubscribedChannel(userId, channelId)
}

// DestroyChannel 销毁频道
func (c *ChannelAdmin) DestroyChannel(channelId string) (*utilities.IMResult, error) {
	input := pojos.InputChannelId{
		ChannelId: channelId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Destroy_Channel, input)
}

// GetChannelInfoList 获取频道信息列表
func (c *ChannelAdmin) GetChannelInfoList(count, offset int) (*utilities.IMResult, error) {
	input := pojos.InputCountOffset{
		Count:  count,
		Offset: offset,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.List_Channel_Info, input)
}

// BatchSubscribeChannel 批量订阅频道
func (c *ChannelAdmin) BatchSubscribeChannel(channelId string, userIds []string) (*utilities.IMResult, error) {
	input := pojos.InputSubscribeChannelBatch{
		ChannelId: channelId,
		UserIds:   userIds,
		Subscribe: 1,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Batch_Subscribe_Channel, input)
}

// BatchUnsubscribeChannel 批量取消订阅频道
func (c *ChannelAdmin) BatchUnsubscribeChannel(channelId string, userIds []string) (*utilities.IMResult, error) {
	input := pojos.InputSubscribeChannelBatch{
		ChannelId: channelId,
		UserIds:   userIds,
		Subscribe: 0,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Batch_Subscribe_Channel, input)
}

// GetChannelSubscribers 获取频道订阅用户ID列表
func (c *ChannelAdmin) GetChannelSubscribers(channelId string, count, offset int) (*utilities.IMResult, error) {
	input := pojos.InputStringCountOffset{
		Target: channelId,
		Count:  count,
		Offset: offset,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.List_Channel_Subscriber, input)
}
