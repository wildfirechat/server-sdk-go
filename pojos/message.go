package pojos

// MessagePayload 消息内容载荷
type MessagePayload struct {
	Type              int      `json:"type"`
	SearchableContent string   `json:"searchableContent,omitempty"`
	PushContent       string   `json:"pushContent,omitempty"`
	PushData          string   `json:"pushData,omitempty"`
	Content           string   `json:"content,omitempty"`
	Base64edData      string   `json:"base64edData,omitempty"`
	MediaType         int      `json:"mediaType,omitempty"`
	RemoteMediaUrl    string   `json:"remoteMediaUrl,omitempty"`
	PersistFlag       int      `json:"persistFlag,omitempty"`
	ExpireDuration    int      `json:"expireDuration,omitempty"`
	MentionedType     int      `json:"mentionedType,omitempty"`
	MentionedTarget   []string `json:"mentionedTarget,omitempty"`
	Extra             string   `json:"extra,omitempty"`
}

// Conversation 会话信息
type Conversation struct {
	Type   int    `json:"type"`
	Target string `json:"target"`
	Line   int    `json:"line,omitempty"`
}

// SendMessageData 发送消息请求数据
type SendMessageData struct {
	Sender      string         `json:"sender"`
	Conv        Conversation   `json:"conv"`
	Payload     MessagePayload `json:"payload"`
	ToUsers     []string       `json:"toUsers,omitempty"`
	UserMessage bool           `json:"userMessage,omitempty"`
}

// SendMessageResult 发送消息结果
type SendMessageResult struct {
	MessageUid int64 `json:"messageUid"`
	Timestamp  int64 `json:"timestamp"`
}

// RecallMessageData 撤回消息请求数据
type RecallMessageData struct {
	Operator   string `json:"operator"`
	MessageUid int64  `json:"messageUid"`
	UserRecall bool   `json:"userRecall,omitempty"`
}

// DeleteMessageData 删除消息请求数据
type DeleteMessageData struct {
	MessageUid int64 `json:"messageUid"`
}

// UpdateMessageContentData 更新消息内容请求数据
type UpdateMessageContentData struct {
	Operator        string         `json:"operator"`
	MessageUid      int64          `json:"messageUid"`
	Payload         MessagePayload `json:"payload"`
	Distribute      int            `json:"distribute"`
	UpdateTimestamp int64          `json:"updateTimestamp"`
	MeshLocal       int            `json:"meshLocal,omitempty"`
}

// BroadMessageData 广播消息请求数据
type BroadMessageData struct {
	Sender  string         `json:"sender"`
	Line    int            `json:"line"`
	Payload MessagePayload `json:"payload"`
}

// BroadMessageResult 广播消息结果
type BroadMessageResult struct {
	Count int `json:"count"`
}

// MulticastMessageData 群发消息请求数据
type MulticastMessageData struct {
	Sender  string         `json:"sender"`
	Targets []string       `json:"targets"`
	Line    int            `json:"line"`
	Payload MessagePayload `json:"payload"`
}

// MultiMessageResult 群发消息结果
type MultiMessageResult struct {
	MessageUid int64 `json:"messageUid"`
	Timestamp  int64 `json:"timestamp"`
}

// RecallMultiCastMessageData 撤回群发消息请求数据
type RecallMultiCastMessageData struct {
	Operator   string   `json:"operator"`
	MessageUid int64    `json:"messageUid"`
	Receivers  []string `json:"receivers"`
}

// InputMessageUid 消息UID请求
type InputMessageUid struct {
	MessageUid int64 `json:"messageUid"`
}

// InputGetMessages 按用户和会话分页获取消息请求
type InputGetMessages struct {
	UserId       string       `json:"userId"`
	Conversation Conversation `json:"conversation"`
	ContentTypes []int        `json:"contentTypes,omitempty"`
	BeforeUid    int64        `json:"beforeUid"`
	Count        int          `json:"count"`
	NewMsg       bool         `json:"newMsg"`
}

// OutputMessageData 消息数据
type OutputMessageData struct {
	MessageId int64          `json:"messageId"`
	Sender    string         `json:"sender"`
	Conv      Conversation   `json:"conversation"`
	Payload   MessagePayload `json:"payload"`
	Timestamp int64          `json:"timestamp"`
}

// InputClearUserMessages 清除用户消息请求
type InputClearUserMessages struct {
	UserId       string       `json:"userId"`
	Conversation Conversation `json:"conversation"`
	FromTime     int64        `json:"fromTime"`
	ToTime       int64        `json:"toTime"`
}

// InputUserConversation 用户会话请求
type InputUserConversation struct {
	UserId       string       `json:"userId"`
	Conversation Conversation `json:"conversation"`
}

// InputGetConvReadTime 获取会话已读时间请求
type InputGetConvReadTime struct {
	UserId   string `json:"userId"`
	ConvType int    `json:"convType"`
	Target   string `json:"target"`
	Line     int    `json:"line"`
}

// OutputTimestamp 时间戳结果
type OutputTimestamp struct {
	Timestamp int64 `json:"timestamp"`
}

// RepublishChannelMessageData 重新发布频道消息请求数据
type RepublishChannelMessageData struct {
	MessageId int64    `json:"messageId"`
	Targets   []string `json:"targets"`
}

// ImportMessage 导入的单条消息
type ImportMessage struct {
	Sender       string         `json:"sender"`
	Conversation Conversation   `json:"conversation"`
	Payload      MessagePayload `json:"payload"`
	Receivers    []string       `json:"receivers,omitempty"`
	Timestamp    int64          `json:"timestamp"`
}

// ImportMessagesData 导入消息请求数据
type ImportMessagesData struct {
	Messages []ImportMessage `json:"messages"`
}
