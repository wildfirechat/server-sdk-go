package pojos

// RelationPojo 好友关系信息
type RelationPojo struct {
	UserId   string `json:"userId"`
	TargetId string `json:"targetId"`
	Alias    string `json:"alias"`
	Extra    string `json:"extra"`
	Status   int    `json:"status"`
}

// InputSendFriendRequest 发送好友请求
type InputSendFriendRequest struct {
	UserId    string `json:"userId"`
	FriendUid string `json:"friendUid"`
	Reason    string `json:"reason"`
	Force     bool   `json:"force"`
}

// InputUpdateFriendRequest 更新好友请求状态
type InputUpdateFriendRequest struct {
	UserId    string `json:"userId"`
	FriendUid string `json:"friendUid"`
	Status    int    `json:"status"`
	Extra     string `json:"extra,omitempty"`
}

// InputGetFriendRequest 获取好友请求
type InputGetFriendRequest struct {
	UserId string `json:"userId"`
}

// OutputGetFriendRequest 获取好友请求结果
type OutputGetFriendRequest struct {
	Requests []FriendRequest `json:"requests"`
}

// FriendRequest 好友请求信息
type FriendRequest struct {
	UserId    string `json:"userId"`
	FriendUid string `json:"friendUid"`
	Hello     string `json:"hello"`
	Status    int    `json:"status"`
	Extra     string `json:"extra"`
	Timestamp int64  `json:"timestamp"`
}

// InputGetFriendAlias 获取好友别名请求
type InputGetFriendAlias struct {
	Operator string `json:"operator"`
	TargetId string `json:"targetId"`
}

// InputUpdateFriendAlias 更新好友别名请求
type InputUpdateFriendAlias struct {
	Operator  string `json:"operator"`
	TargetId  string `json:"targetId"`
	Alias     string `json:"alias"`
}

// InputUpdateFriendExtra 更新好友额外信息请求
type InputUpdateFriendExtra struct {
	Operator string `json:"operator"`
	TargetId string `json:"targetId"`
	Extra    string `json:"extra"`
}

// InputSetUserBlacklist 设置用户黑名单请求
type InputSetUserBlacklist struct {
	UserId    string `json:"userId"`
	TargetUid string `json:"targetUid"`
	Status    int    `json:"status"`
}
