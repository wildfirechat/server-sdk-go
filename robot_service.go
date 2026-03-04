package wfc

import (
	"io"

	"github.com/wildfirechat/server-sdk-go/utilities"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math/rand"
	"time"

	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// RobotService 机器人服务类
type RobotService struct {
	httpUtils *utilities.RobotHttpUtils
}

// NewRobotService 创建机器人服务实例
func NewRobotService(url, robotId, robotSecret string) *RobotService {
	return &RobotService{
		httpUtils: utilities.NewRobotHttpUtils(url, robotId, robotSecret),
	}
}

// GetRobotId 获取机器人ID
func (r *RobotService) GetRobotId() string {
	return r.httpUtils.GetRobotId()
}

// GetProfile 获取机器人资料
func (r *RobotService) GetProfile() (*utilities.IMResult, error) {
	return r.httpUtils.HttpJsonPost(common.Robot_Get_Profile, nil)
}

// UpdateProfile 更新机器人资料
func (r *RobotService) UpdateProfile(profileType int, value string) (*utilities.IMResult, error) {
	pojo := pojos.IntStringPairPojo{
		First:  profileType,
		Second: value,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Update_Profile, pojo)
}

// SetCallback 设置机器人回调地址
func (r *RobotService) SetCallback(callbackUrl string) (*utilities.IMResult, error) {
	pojo := pojos.RobotCallbackPojo{
		Url: callbackUrl,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Set_Callback, pojo)
}

// GetCallback 获取机器人回调地址
func (r *RobotService) GetCallback() (*utilities.IMResult, error) {
	return r.httpUtils.HttpJsonPost(common.Robot_Get_Callback, nil)
}

// DeleteCallback 删除机器人回调地址
func (r *RobotService) DeleteCallback() (*utilities.IMResult, error) {
	return r.httpUtils.HttpJsonPost(common.Robot_Delete_Callback, nil)
}

// SendMessage 发送消息
func (r *RobotService) SendMessage(sender string, conversation pojos.Conversation, 
	payload pojos.MessagePayload) (*utilities.IMResult, error) {
	return r.SendMessageWithToUsers(sender, conversation, payload, nil)
}

// SendMessageWithToUsers 发送消息（指定接收用户）
func (r *RobotService) SendMessageWithToUsers(sender string, conversation pojos.Conversation, 
	payload pojos.MessagePayload, toUsers []string) (*utilities.IMResult, error) {
	
	messageData := pojos.SendMessageData{
		Sender:  sender,
		Conv:    conversation,
		Payload: payload,
		ToUsers: toUsers,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Message_Send, messageData)
}

// ReplyMessage 回复消息
func (r *RobotService) ReplyMessage(messageUid int64, payload pojos.MessagePayload, 
	only2Sender bool) (*utilities.IMResult, error) {
	
	messageData := pojos.ReplyMessageData{
		MessageUid:  messageUid,
		Payload:     payload,
		Only2Sender: only2Sender,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Message_Reply, messageData)
}

// RecallMessage 撤回消息
func (r *RobotService) RecallMessage(messageUid int64) (*utilities.IMResult, error) {
	messageData := pojos.RecallMessageData{
		MessageUid: messageUid,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Message_Recall, messageData)
}

// UpdateMessage 更新消息
func (r *RobotService) UpdateMessage(messageUid int64, payload pojos.MessagePayload) (*utilities.IMResult, error) {
	updateMessageContentData := pojos.UpdateMessageContentData{
		MessageUid:      messageUid,
		Payload:         payload,
		UpdateTimestamp: 0,
		Distribute:      1,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Message_Update, updateMessageContentData)
}

// GetUserInfo 获取用户信息
func (r *RobotService) GetUserInfo(userId string) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		UserId: userId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_User_Info, getUserInfo)
}

// GetUserInfoByMobile 根据手机号获取用户信息
func (r *RobotService) GetUserInfoByMobile(phone string) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		Mobile: phone,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_User_Info, getUserInfo)
}

// GetUserInfoByName 根据用户名获取用户信息
func (r *RobotService) GetUserInfoByName(userName string) (*utilities.IMResult, error) {
	getUserInfo := pojos.InputGetUserInfo{
		Name: userName,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_User_Info, getUserInfo)
}

// CreateGroup 创建群组
func (r *RobotService) CreateGroup(groupInfo pojos.PojoGroupInfo, members []pojos.PojoGroupMember, 
	memberExtra string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	pojoGroup := pojos.PojoGroup{
		GroupInfo: groupInfo,
		Members:   members,
	}
	
	createGroup := pojos.InputCreateGroup{
		Group:         pojoGroup,
		MemberExtra:   memberExtra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	
	return r.httpUtils.HttpJsonPost(common.Robot_Create_Group, createGroup)
}

// GetGroupInfo 获取群组信息
func (r *RobotService) GetGroupInfo(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Get_Info, input)
}

// DismissGroup 解散群组
func (r *RobotService) DismissGroup(groupId string, toLines []int, 
	notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	dismissGroup := pojos.InputDismissGroup{
		GroupId:       groupId,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Dismiss, dismissGroup)
}

// TransferGroup 转让群组
func (r *RobotService) TransferGroup(groupId, newOwner string, toLines []int, 
	notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	transferGroup := pojos.InputTransferGroup{
		GroupId:       groupId,
		NewOwner:      newOwner,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Transfer, transferGroup)
}

// ModifyGroupInfo 修改群组信息
func (r *RobotService) ModifyGroupInfo(groupId string, modifyType int, value string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	modifyGroupInfo := pojos.InputModifyGroupInfo{
		GroupId:       groupId,
		Type:          modifyType,
		Value:         value,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Modify_Info, modifyGroupInfo)
}

// GetGroupMembers 获取群组成员列表
func (r *RobotService) GetGroupMembers(groupId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroup{
		GroupId: groupId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Member_List, input)
}

// GetGroupMember 获取群组成员信息
func (r *RobotService) GetGroupMember(groupId, memberId string) (*utilities.IMResult, error) {
	input := pojos.InputGetGroupMember{
		GroupId:  groupId,
		MemberId: memberId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Member_Get, input)
}

// AddGroupMembers 添加群组成员
func (r *RobotService) AddGroupMembers(groupId string, groupMembers []pojos.PojoGroupMember, 
	memberExtra string, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	addGroupMember := pojos.InputAddGroupMember{
		GroupId:       groupId,
		Members:       groupMembers,
		MemberExtra:   memberExtra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Member_Add, addGroupMember)
}

// SetGroupManager 设置或取消群组管理员
func (r *RobotService) SetGroupManager(groupId string, groupMemberIds []string, 
	isManager bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	addGroupMember := pojos.InputSetGroupManager{
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isManager,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Set_Manager, addGroupMember)
}

// MuteGroupMember 禁言或解禁群组成员
func (r *RobotService) MuteGroupMember(groupId string, groupMemberIds []string, 
	isMute bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	muteGroupMember := pojos.InputMuteGroupMember{
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isMute,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Mute_Member, muteGroupMember)
}

// AllowGroupMember 允许或禁止群组成员发言
func (r *RobotService) AllowGroupMember(groupId string, groupMemberIds []string, 
	isAllow bool, toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	allowGroupMember := pojos.InputMuteGroupMember{
		GroupId:       groupId,
		Members:       groupMemberIds,
		IsManager:     isAllow,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Allow_Member, allowGroupMember)
}

// KickoffGroupMembers 踢出群组成员
func (r *RobotService) KickoffGroupMembers(groupId string, groupMemberIds []string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	kickoffGroupMember := pojos.InputKickoffGroupMember{
		GroupId:       groupId,
		Members:       groupMemberIds,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Member_Kickoff, kickoffGroupMember)
}

// QuitGroup 退出群组
func (r *RobotService) QuitGroup(groupId string, toLines []int, 
	notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	quitGroup := pojos.InputQuitGroup{
		GroupId:       groupId,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Member_Quit, quitGroup)
}

// SetGroupMemberAlias 设置群组成员别名
func (r *RobotService) SetGroupMemberAlias(groupId, memberId, alias string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	input := pojos.InputSetGroupMemberAlias{
		GroupId:       groupId,
		MemberId:      memberId,
		Alias:         alias,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Set_Member_Alias, input)
}

// SetGroupMemberExtra 设置群组成员额外信息
func (r *RobotService) SetGroupMemberExtra(groupId, memberId, extra string, 
	toLines []int, notifyMessage *pojos.MessagePayload) (*utilities.IMResult, error) {
	
	input := pojos.InputSetGroupMemberExtra{
		GroupId:       groupId,
		MemberId:      memberId,
		Extra:         extra,
		ToLines:       toLines,
		NotifyMessage: notifyMessage,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Group_Set_Member_Extra, input)
}

// ApplicationGetUserInfo 通过应用授权码获取用户信息
func (r *RobotService) ApplicationGetUserInfo(authCode string) (*utilities.IMResult, error) {
	input := pojos.InputApplicationGetUserInfo{
		AuthCode: authCode,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Application_Get_UserInfo, input)
}

// GetApplicationSignature 获取应用签名
func (r *RobotService) GetApplicationSignature() *pojos.OutputApplicationConfigData {
	nonce := rand.Intn(100000) + 3
	timestamp := time.Now().Unix()
	
	robotId := r.httpUtils.GetRobotId()
	robotSecret := r.httpUtils.GetRobotSecret()
	
	str := fmt.Sprintf("%d|%s|%d|%s", nonce, robotId, timestamp, robotSecret)
	sign := sha1Sum(str)
	
	configData := &pojos.OutputApplicationConfigData{
		AppId:     robotId,
		AppType:   1, // ApplicationType_Robot
		Timestamp: timestamp,
		NonceStr:  fmt.Sprintf("%d", nonce),
		Signature: sign,
	}
	return configData
}

// SendConferenceRequest 发送会议请求
func (r *RobotService) SendConferenceRequest(robotId, clientId, request string, 
	sessionId int64, roomId, data string, advance bool) (*utilities.IMResult, error) {
	
	input := pojos.InputConferenceRequest{
		UserId:    robotId,
		ClientId:  clientId,
		Request:   request,
		SessionId: sessionId,
		RoomId:    roomId,
		Data:      data,
		Advance:   advance,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Conference_Request, input)
}

// ============================================
// 朋友圈相关方法
// ============================================

// PostMomentsFeed 发布朋友圈动态
func (r *RobotService) PostMomentsFeed(contentType int, text string, medias []pojos.MediaEntry, 
	toUsers, excludeUsers, mentionedUsers []string, extra string) (*utilities.IMResult, error) {
	
	feedPojo := pojos.FeedPojo{
		Type:   contentType,
		Text:   text,
		Medias: medias,
		To:     toUsers,
		Ex:     excludeUsers,
		Mu:     mentionedUsers,
		Extra:  extra,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Post_Feed, feedPojo)
}

// UpdateMomentsFeed 更新朋友圈动态
func (r *RobotService) UpdateMomentsFeed(feedId int64, contentType int, text string, medias []pojos.MediaEntry,
	toUsers, excludeUsers, mentionedUsers []string, extra string) (*utilities.IMResult, error) {
	
	feedPojo := pojos.FeedPojo{
		FeedId: feedId,
		Type:   contentType,
		Text:   text,
		Medias: medias,
		To:     toUsers,
		Ex:     excludeUsers,
		Mu:     mentionedUsers,
		Extra:  extra,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Feed, feedPojo)
}

// GetMomentsFeeds 获取朋友圈动态列表
func (r *RobotService) GetMomentsFeeds(feedId int64, count int, user string) (*utilities.IMResult, error) {
	requestPojo := pojos.PullFeedRequestPojo{
		FeedId: feedId,
		Count:  count,
		User:   user,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Pull_Feeds, requestPojo)
}

// GetMomentsFeed 获取单个朋友圈动态
func (r *RobotService) GetMomentsFeed(feedId int64) (*utilities.IMResult, error) {
	requestPojo := pojos.PullOneFeedRequestPojo{
		FeedId: feedId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Fetch_Feed, requestPojo)
}

// DeleteMomentsFeed 删除朋友圈动态
func (r *RobotService) DeleteMomentsFeed(feedId int64) (*utilities.IMResult, error) {
	requestPojo := pojos.IdPojo{
		Id: feedId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Recall_Feed, requestPojo)
}

// PostMomentsComment 发布朋友圈评论
func (r *RobotService) PostMomentsComment(feedId, replyId int64, commentType int, text, replyTo, extra string) (*utilities.IMResult, error) {
	commentPojo := pojos.CommentPojo{
		FeedId:  feedId,
		ReplyId: replyId,
		Type:    commentType,
		Text:    text,
		ReplyTo: replyTo,
		Extra:   extra,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Post_Comment, commentPojo)
}

// DeleteMomentsComment 删除朋友圈评论
func (r *RobotService) DeleteMomentsComment(feedId, commentId int64) (*utilities.IMResult, error) {
	requestPojo := pojos.IdPojo{
		Id:  commentId,
		Id2: feedId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Recall_Comment, requestPojo)
}

// GetUserMomentsProfile 获取用户朋友圈资料
func (r *RobotService) GetUserMomentsProfile(userId string) (*utilities.IMResult, error) {
	requestPojo := pojos.PullProfileRequestPojo{
		UserId: userId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Fetch_Profiles, requestPojo)
}

// UpdateMomentsBackgroundUrl 更新朋友圈背景图
func (r *RobotService) UpdateMomentsBackgroundUrl(url string) (*utilities.IMResult, error) {
	// 背景图URL通过extra字段传递
	feedPojo := pojos.FeedPojo{
		Extra: url,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Profiles_Value, feedPojo)
}

// UpdateMomentsStrangerVisibleCount 更新陌生人可见数量
func (r *RobotService) UpdateMomentsStrangerVisibleCount(count int) (*utilities.IMResult, error) {
	requestPojo := pojos.PushProfileValueRequestPojo{
		Value: count,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Profiles_Value, requestPojo)
}

// UpdateMomentsVisibleScope 更新朋友圈可见范围
func (r *RobotService) UpdateMomentsVisibleScope(scope int) (*utilities.IMResult, error) {
	requestPojo := pojos.PushProfileValueRequestPojo{
		Value: scope,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Profiles_Value, requestPojo)
}

// UpdateMomentsBlackList 更新朋友圈黑名单
func (r *RobotService) UpdateMomentsBlackList(addList, removeList []string) (*utilities.IMResult, error) {
	requestPojo := pojos.PushProfileListRequestPojo{
		AddList:    addList,
		RemoveList: removeList,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Profiles_List_Value, requestPojo)
}

// UpdateMomentsBlockList 更新朋友圈屏蔽列表
func (r *RobotService) UpdateMomentsBlockList(addList, removeList []string) (*utilities.IMResult, error) {
	requestPojo := pojos.PushProfileListRequestPojo{
		AddList:    addList,
		RemoveList: removeList,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Moments_Update_Profiles_List_Value, requestPojo)
}

// Close 关闭服务，实现 io.Closer 接口
func (r *RobotService) Close() error {
	r.httpUtils.Close()
	return nil
}

// sha1Sum 计算SHA1哈希
func sha1Sum(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}

// 确保 RobotService 实现了 io.Closer 接口
var _ io.Closer = (*RobotService)(nil)
