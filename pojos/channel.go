package pojos

// InputCreateChannel 创建频道请求
type InputCreateChannel struct {
	Name     string `json:"name"`
	Owner    string `json:"owner"`
	Portrait string `json:"portrait,omitempty"`
	TargetId string `json:"targetId,omitempty"`
	Extra    string `json:"extra,omitempty"`
	Auto     int    `json:"auto,omitempty"`
	Secret   string `json:"secret,omitempty"`
	Callback string `json:"callback,omitempty"`
	Desc     string `json:"desc,omitempty"`
	State    int    `json:"state,omitempty"`
	UpdateDt int64  `json:"updateDt,omitempty"`
}

// OutputCreateChannel 创建频道结果
type OutputCreateChannel struct {
	TargetId string `json:"targetId"`
	Name     string `json:"name"`
	Portrait string `json:"portrait"`
	Owner    string `json:"owner"`
	Secret   string `json:"secret"`
	Extra    string `json:"extra"`
	Status   int    `json:"status"`
}

// OutputGetChannelInfo 获取频道信息结果
type OutputGetChannelInfo struct {
	TargetId string `json:"targetId"`
	Name     string `json:"name"`
	Portrait string `json:"portrait"`
	Owner    string `json:"owner"`
	Secret   string `json:"secret"`
	Extra    string `json:"extra"`
	State    int    `json:"state"`
	Callback string `json:"callback"`
	Auto     int    `json:"auto"`
}

// OutputBooleanValue 布尔值结果
type OutputBooleanValue struct {
	Value bool `json:"value"`
}

// ChannelSubscriber 频道订阅者
type ChannelSubscriber struct {
	UserId string `json:"userId"`
}

// OutputChannelSubscriberList 频道订阅者列表
type OutputChannelSubscriberList struct {
	Subscribers []ChannelSubscriber `json:"subscribers"`
}

// InputChannelId 频道ID请求
type InputChannelId struct {
	ChannelId string `json:"channelId"`
}

// InputSubscribeChannel 订阅/取消订阅频道请求
type InputSubscribeChannel struct {
	ChannelId string `json:"channelId"`
	UserId    string `json:"userId"`
	Subscribe int    `json:"subscribe"` // 1 = 订阅, 0 = 取消订阅
}

// InputSubscribeChannelBatch 批量订阅/取消订阅频道请求
type InputSubscribeChannelBatch struct {
	ChannelId string   `json:"channelId"`
	UserIds   []string `json:"userIds"`
	Subscribe int      `json:"subscribe"` // 1 = 订阅, 0 = 取消订阅
}

// InputStringCountOffset 目标与数量偏移量请求
type InputStringCountOffset struct {
	Target string `json:"target"`
	Count  int    `json:"count"`
	Offset int    `json:"offset"`
}
