package pojos

// RobotCallbackPojo 机器人回调信息
type RobotCallbackPojo struct {
	Url string `json:"url"`
}

// ReplyMessageData 回复消息请求数据
type ReplyMessageData struct {
	MessageUid   int64          `json:"messageUid"`
	Payload      MessagePayload `json:"payload"`
	Only2Sender  bool           `json:"only2Sender"`
}

// OutputApplicationConfigData 应用配置数据
type OutputApplicationConfigData struct {
	AppId     string `json:"appId"`
	AppType   int    `json:"appType"`
	Timestamp int64  `json:"timestamp"`
	NonceStr  string `json:"nonceStr"`
	Signature string `json:"signature"`
}
