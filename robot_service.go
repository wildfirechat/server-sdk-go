package wfc

import (
	"io"

	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"github.com/wildfirechat/server-sdk-go/utilities"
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
	return r.UpdateMessageWithDistribute(messageUid, payload, true)
}

// UpdateMessageWithDistribute 更新消息内容（可指定是否分发给在线用户）
func (r *RobotService) UpdateMessageWithDistribute(messageUid int64, payload pojos.MessagePayload, distribute bool) (*utilities.IMResult, error) {
	distributeInt := 0
	if distribute {
		distributeInt = 1
	}
	updateMessageContentData := pojos.UpdateMessageContentData{
		MessageUid:      messageUid,
		Payload:         payload,
		UpdateTimestamp: 0,
		Distribute:      distributeInt,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Message_Update, updateMessageContentData)
}

// GetMessage 获取单条消息，只能是机器人参与会话中的消息
func (r *RobotService) GetMessage(messageUid int64) (*utilities.IMResult, error) {
	input := pojos.InputMessageUid{
		MessageUid: messageUid,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Get_Message, input)
}

// GetMessages 按用户和会话分页获取消息（仅专业版支持）
// userId 只能是当前机器人ID或者机器人owner的用户ID。
func (r *RobotService) GetMessages(userId string, conversation pojos.Conversation, contentTypes []int,
	beforeUid int64, count int, newMsg bool) (*utilities.IMResult, error) {

	input := pojos.InputGetMessages{
		UserId:       userId,
		Conversation: conversation,
		ContentTypes: contentTypes,
		BeforeUid:    beforeUid,
		Count:        count,
		NewMsg:       newMsg,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Get_Messages, input)
}

// GetUserInfoByEmail 根据邮箱获取用户信息列表
func (r *RobotService) GetUserInfoByEmail(email string) (*utilities.IMResult, error) {
	return r.httpUtils.HttpJsonPost(common.Robot_User_Get_Email_Info, email)
}

// GetBatchUsers 批量获取用户信息
func (r *RobotService) GetBatchUsers(userIds []string) (*utilities.IMResult, error) {
	input := pojos.InputStringList{
		List: userIds,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_User_Batch_Get_Infos, input)
}

// GetOwnerFriendList 获取机器人 owner 的好友列表
func (r *RobotService) GetOwnerFriendList() (*utilities.IMResult, error) {
	return r.httpUtils.HttpJsonPost(common.Robot_Friend_Get_List, nil)
}

// SearchUserByDisplayName 根据昵称搜索用户
func (r *RobotService) SearchUserByDisplayName(keyword string) (*utilities.IMResult, error) {
	req := pojos.PojoSearchUserReq{
		SearchType: 100,
		Keyword:    keyword,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Search_User, req)
}

// GetUserRobots 获取指定用户拥有的机器人列表
func (r *RobotService) GetUserRobots(userId string) (*utilities.IMResult, error) {
	input := pojos.InputUserId{
		UserId: userId,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Get_User_Robots, input)
}

// UpdateConversationUserSetting 设置会话级别用户设置，支持单聊和群聊。
// 会话内所有用户（机器人除外）都会收到scope为31，key为convType-line-target_type的用户设置变更。
func (r *RobotService) UpdateConversationUserSetting(conversation pojos.Conversation, settingType int, value string) (*utilities.IMResult, error) {
	input := pojos.InputConversationUserSetting{
		Conversation: conversation,
		Type:         settingType,
		Value:        value,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Conversation_Set_User_Setting, input)
}

// SetOnline 设置当前公众号是否在线。如果在线的话，需要周期性的报告在线，不大于10分钟。
func (r *RobotService) SetOnline(platform int, isOnline bool) (*utilities.IMResult, error) {
	second := 0
	if isOnline {
		second = 1
	}
	requestPojo := pojos.IntPairPojo{
		First:  platform,
		Second: second,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Set_Online, requestPojo)
}

// GetPresignedUploadUrl 获取预签名上传地址
func (r *RobotService) GetPresignedUploadUrl(fileName string, mediaType int, contentType string) (*utilities.IMResult, error) {
	requestPojo := pojos.InputGetPresignedUploadUrl{
		FileName:    fileName,
		MediaType:   mediaType,
		ContentType: contentType,
	}
	return r.httpUtils.HttpJsonPost(common.Robot_Get_Presigned_Upload_Url, requestPojo)
}

// UploadFile 上传文件（默认按普通文件类型上传）
// 流程：先调用GetPresignedUploadUrl获取预签名上传地址，然后直接上传文件。
func (r *RobotService) UploadFile(filePath string) (*utilities.IMResult, error) {
	return r.UploadFileWithOptions(filePath, MessageMediaTypeFile, "")
}

// UploadFileWithOptions 上传文件（指定媒体类型和Content-Type）
// 如果contentType为空，将根据文件名自动识别。
func (r *RobotService) UploadFileWithOptions(filePath string, mediaType int, contentType string) (*utilities.IMResult, error) {
	if filePath == "" {
		return nil, fmt.Errorf("文件路径不能为空")
	}
	fileName := filepathBase(filePath)
	data, err := osReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("读取文件失败: %v", err)
	}
	return r.UploadFileDataWithOptions(data, fileName, mediaType, contentType)
}

// UploadFileData 上传文件内容（默认按普通文件类型上传）
// fileName 为文件名，用于确定Content-Type及对象存储中的文件名
func (r *RobotService) UploadFileData(data []byte, fileName string) (*utilities.IMResult, error) {
	return r.UploadFileDataWithOptions(data, fileName, MessageMediaTypeFile, "")
}

// UploadFileDataWithOptions 上传文件内容（指定媒体类型和Content-Type）
// fileName 为文件名，用于确定Content-Type及对象存储中的文件名
func (r *RobotService) UploadFileDataWithOptions(data []byte, fileName string, mediaType int, contentType string) (*utilities.IMResult, error) {
	return doUploadFile(data, fileName, mediaType, contentType, r.GetPresignedUploadUrl)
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
