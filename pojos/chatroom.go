package pojos

// OutputCreateChatroom 创建聊天室结果
type OutputCreateChatroom struct {
	ChatroomId string `json:"chatroomId"`
}

// OutputGetChatroomInfo 获取聊天室信息结果
type OutputGetChatroomInfo struct {
	ChatroomId string `json:"chatroomId"`
	Title      string `json:"title"`
	Desc       string `json:"desc"`
	Portrait   string `json:"portrait"`
	Extra      string `json:"extra"`
	State      int    `json:"state"`
	MemberCount int  `json:"memberCount"`
	CreateDt   int64  `json:"createDt"`
	UpdateDt   int64  `json:"updateDt"`
}

// OutputUserChatroom 用户聊天室信息
type OutputUserChatroom struct {
	ChatroomId string `json:"chatroomId"`
}

// OutputChatroomBlackInfos 聊天室黑名单信息
type OutputChatroomBlackInfos struct {
	Infos []OutputChatroomBlackInfo `json:"infos"`
}

// OutputChatroomBlackInfo 聊天室黑名单信息项
type OutputChatroomBlackInfo struct {
	UserId string `json:"userId"`
	Status int    `json:"status"`
}

// InputChatroomId 聊天室ID请求
type InputChatroomId struct {
	ChatroomId string `json:"chatroomId"`
}

// InputSetChatroomBlacklist 设置聊天室黑名单请求
type InputSetChatroomBlacklist struct {
	ChatroomId string `json:"chatroomId"`
	UserId     string `json:"userId"`
	Status     int    `json:"status"`
}

// InputSetChatroomManager 设置聊天室管理员请求
type InputSetChatroomManager struct {
	ChatroomId string `json:"chatroomId"`
	UserId     string `json:"userId"`
	Status     int    `json:"status"`
}
