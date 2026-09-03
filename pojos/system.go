package pojos

// SystemSettingPojo 系统设置
type SystemSettingPojo struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Desc     string `json:"desc"`
	UpdateDt int64  `json:"updateDt"`
}

// UserSettingPojo 用户设置
type UserSettingPojo struct {
	UserId   string `json:"userId"`
	Scope    int    `json:"scope"`
	Key      string `json:"key"`
	Value    string `json:"value"`
	UpdateDt int64  `json:"updateDt"`
}

// InputUserSetting 用户设置请求
type InputUserSetting struct {
	UserId string `json:"userId"`
	Scope  int    `json:"scope"`
	Key    string `json:"key"`
	Value  string `json:"value"`
}

// InputGetUserSetting 获取用户设置请求
type InputGetUserSetting struct {
	UserId string `json:"userId"`
	Scope  int    `json:"scope"`
	Key    string `json:"key"`
}

// HealthCheckResult 健康检查结果
type HealthCheckResult struct {
	Status string `json:"status"`
	Time   int64  `json:"time"`
}

// InputStringList 字符串列表请求
type InputStringList struct {
	List []string `json:"list"`
}

// IntStringPairPojo 整数字符串对
type IntStringPairPojo struct {
	First  int    `json:"first"`
	Second string `json:"second"`
}

// GetConversationFilesPojo 获取会话文件请求
type GetConversationFilesPojo struct {
	ConversationType int    `json:"conversationType"`
	Target           string `json:"target"`
	Line             int    `json:"line"`
	UserId           string `json:"userId"`
	Offset           int    `json:"offset"`
	Desc             bool   `json:"desc"`
	Count            int    `json:"count"`
}

// GetUserFilesPojo 获取用户文件请求
type GetUserFilesPojo struct {
	UserId string `json:"userId"`
	Offset int    `json:"offset"`
	Desc   bool   `json:"desc"`
	Count  int    `json:"count"`
}

// LongPojo 长整型请求
type LongPojo struct {
	Value int64 `json:"value"`
}

// FilePojo 文件信息
type FilePojo struct {
	MessageId  int64  `json:"messageId"`
	FileName   string `json:"fileName"`
	FileSize   int64  `json:"fileSize"`
	FileUrl    string `json:"fileUrl"`
	MediaType  int    `json:"mediaType"`
	CreatedAt  int64  `json:"createdAt"`
	ExpireAt   int64  `json:"expireAt"`
	Searchable string `json:"searchable"`
}

// FilesPojo 文件列表
type FilesPojo struct {
	Files []FilePojo `json:"files"`
}

// InputStringValue 字符串值请求
type InputStringValue struct {
	Value string `json:"value"`
}

// InputAddFriendRequest 添加好友请求
type InputAddFriendRequest struct {
	UserId    string `json:"userId"`
	FriendUid string `json:"friendUid"`
	Reason    string `json:"reason"`
	Force     bool   `json:"force"`
}

// InputHandleFriendRequest 处理好友请求
type InputHandleFriendRequest struct {
	UserId    string `json:"userId"`
	FriendUid string `json:"friendUid"`
	Status    int    `json:"status"`
}

// PojoSearchUserReq 搜索用户请求
type PojoSearchUserReq struct {
	Keyword    string `json:"keyword"`
	SearchType int    `json:"searchType"`
	UserType   int    `json:"userType"`
	Page       int    `json:"page"`
}

// PojoSearchUserRes 搜索用户响应
type PojoSearchUserRes struct {
	Users []InputOutputUserInfo `json:"users"`
	Total int                   `json:"total"`
	Page  int                   `json:"page"`
}

// PojoPublishMessageReq 发布消息请求
type PojoPublishMessageReq struct {
	MessageData SendMessageData `json:"messageData"`
	Receivers   []string        `json:"receivers"`
	MessageId   int64           `json:"messageId"`
}

// PojoAddJoinGroupRequest 添加加群请求
type PojoAddJoinGroupRequest struct {
	Operator string   `json:"operator"`
	GroupId  string   `json:"group_id"`
	UserIds  []string `json:"userIds"`
	Reason   string   `json:"reason"`
	Extra    string   `json:"extra"`
}

// PojoUserConferenceRequest 用户会议请求
type PojoUserConferenceRequest struct {
	ClientId  string `json:"clientID"`
	FromUser  string `json:"fromUser"`
	Request   string `json:"request"`
	SessionId int64  `json:"sessionId"`
	RoomId    string `json:"roomId"`
	Data      string `json:"data"`
	Advanced  bool   `json:"advanced"`
}

// PojoUserConferenceResponse 用户会议响应
type PojoUserConferenceResponse struct {
	Success bool   `json:"success"`
	Data    string `json:"data"`
}

// PojoUserConferenceEvent 用户会议事件
type PojoUserConferenceEvent struct {
	Data     string `json:"data"`
	UserId   string `json:"userId"`
	ClientId string `json:"clientId"`
	IsRobot  bool   `json:"isRobot"`
}

// PojoDomainPingRequest Ping域请求
type PojoDomainPingRequest struct {
	DomainId string `json:"domainId"`
}

// PojoDomainPingResponse Ping域响应
type PojoDomainPingResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// InputOutputDomainInfo 域信息
type InputOutputDomainInfo struct {
	DomainId   string `json:"domainId"`
	Name       string `json:"name"`
	Secret     string `json:"secret"`
	Owner      string `json:"owner"`
	ExpireTime int64  `json:"expireTime"`
}

// InputOutputDomainInfoList 域信息列表
type InputOutputDomainInfoList struct {
	Domains []InputOutputDomainInfo `json:"domains"`
}

// InputGetPresignedUploadUrl 获取预签名上传地址请求
type InputGetPresignedUploadUrl struct {
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	MediaType   int    `json:"mediaType"`
}

// OutputPresignedUploadUrl 预签名上传地址结果
type OutputPresignedUploadUrl struct {
	UploadUrl       string `json:"uploadUrl"`
	BackupUploadUrl string `json:"backupUploadUrl"`
	DownloadUrl     string `json:"downloadUrl"`
	Type            int    `json:"type"`
}

// InputConversationUserSetting 会话用户设置请求
type InputConversationUserSetting struct {
	Conversation Conversation `json:"conversation"`
	Type         int          `json:"type"`
	Value        string       `json:"value"`
}

// IntPairPojo 整数对
type IntPairPojo struct {
	First  int `json:"first"`
	Second int `json:"second"`
}
