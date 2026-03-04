package pojos

// MediaEntry 媒体条目
type MediaEntry struct {
	M string `json:"m"` // 媒体URL
	T string `json:"t"` // 缩略图URL
	W int    `json:"w"` // 宽度
	H int    `json:"h"` // 高度
}

// FeedPojo 朋友圈动态
type FeedPojo struct {
	FeedId    int64         `json:"feedId"`    // 动态ID
	Sender    string        `json:"sender"`    // 发送者
	Timestamp int64         `json:"timestamp"` // 时间戳
	Type      int           `json:"type"`      // 类型
	Text      string        `json:"text"`      // 文本内容
	Medias    []MediaEntry  `json:"medias"`    // 媒体列表
	To        []string      `json:"to"`        // 可见用户列表
	Ex        []string      `json:"ex"`        // 排除用户列表
	Mu        []string      `json:"mu"`        // 提及用户列表
	Extra     string        `json:"extra"`     // 扩展信息
	Comments  []CommentPojo `json:"comments"`  // 评论列表
}

// CommentPojo 评论
type CommentPojo struct {
	CommentId int64  `json:"commentId"` // 评论ID
	ReplyId   int64  `json:"replyId"`   // 回复的评论ID
	Sender    string `json:"sender"`    // 发送者
	Timestamp int64  `json:"timestamp"` // 时间戳
	FeedId    int64  `json:"feedId"`    // 动态ID
	Type      int    `json:"type"`      // 类型
	Text      string `json:"text"`      // 文本内容
	ReplyTo   string `json:"replyTo"`   // 回复给
	Extra     string `json:"extra"`     // 扩展信息
}

// FeedsPojo 动态列表
type FeedsPojo struct {
	Feeds []FeedPojo `json:"feeds"` // 动态列表
}

// PostFeedResult 发布动态结果
type PostFeedResult struct {
	Id        int64 `json:"id"`        // 动态ID
	Timestamp int64 `json:"timestamp"` // 时间戳
}

// PullFeedRequestPojo 拉取动态请求
type PullFeedRequestPojo struct {
	FeedId int64  `json:"feedId"` // 起始动态ID
	Count  int    `json:"count"`  // 数量
	User   string `json:"user"`   // 用户ID
}

// PullOneFeedRequestPojo 拉取单个动态请求
type PullOneFeedRequestPojo struct {
	FeedId int64 `json:"feedId"` // 动态ID
}

// IdPojo ID请求
type IdPojo struct {
	Id  int64 `json:"id"`  // ID
	Id2 int64 `json:"id2"` // ID2（用于删除评论时传feedId）
}

// MomentProfilePojo 朋友圈资料
type MomentProfilePojo struct {
	BgUrl       string   `json:"bgUrl"`       // 背景图URL
	BlackList   []string `json:"blackList"`   // 黑名单
	BlockList   []string `json:"blockList"`   // 屏蔽列表
	Svc         int      `json:"svc"`         // 陌生人可见数量
	VisiableScope int    `json:"visiableScope"` // 可见范围
}

// PullProfileRequestPojo 拉取资料请求
type PullProfileRequestPojo struct {
	UserId string `json:"userId"` // 用户ID
}

// PushProfileValueRequestPojo 更新资料值请求
type PushProfileValueRequestPojo struct {
	Value int `json:"value"` // 值
}

// PushProfileListRequestPojo 更新资料列表请求
type PushProfileListRequestPojo struct {
	AddList    []string `json:"addList"`    // 添加列表
	RemoveList []string `json:"removeList"` // 移除列表
}
