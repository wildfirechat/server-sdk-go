package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// MomentsAdmin 朋友圈管理类
type MomentsAdmin struct{}

// NewMomentsAdmin 创建朋友圈管理实例
func NewMomentsAdmin() *MomentsAdmin {
	return &MomentsAdmin{}
}

// PostFeeds 发布朋友圈
func (m *MomentsAdmin) PostFeeds(feed pojos.FeedPojo) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Admin_Moments_Post_Feed, feed)
}

// PostFeed 发布朋友圈（兼容旧版map方式）
func (m *MomentsAdmin) PostFeed(feed map[string]interface{}) (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Admin_Moments_Post_Feed, feed)
}
