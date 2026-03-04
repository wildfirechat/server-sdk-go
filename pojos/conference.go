package pojos

// ConferenceInfo 会议信息
type ConferenceInfo struct {
	ConferenceId   string `json:"conferenceId"`
	Title          string `json:"title"`
	Desc           string `json:"desc"`
	Portrait       string `json:"portrait"`
	Owner          string `json:"owner"`
	Pin            string `json:"pin"`
	Type           int    `json:"type"`
	AllowSwitchMode bool  `json:"allowSwitchMode"`
	Audience       bool   `json:"audience"`
	Advance        bool   `json:"advance"`
	MaxParticipants int  `json:"maxParticipants"`
	StartTime      int64  `json:"startTime"`
	EndTime        int64  `json:"endTime"`
	Status         int    `json:"status"`
}

// OutputConferenceList 会议列表
type OutputConferenceList struct {
	Conferences []ConferenceInfo `json:"conferences"`
}

// OutputConferenceParticipantList 会议参与者列表
type OutputConferenceParticipantList struct {
	Participants []ConferenceParticipant `json:"participants"`
}

// ConferenceParticipant 会议参与者
type ConferenceParticipant struct {
	UserId      string `json:"userId"`
	Name        string `json:"name"`
	Portrait    string `json:"portrait"`
	JoinTime    int64  `json:"joinTime"`
	AudioMuted  bool   `json:"audioMuted"`
	VideoMuted  bool   `json:"videoMuted"`
	ScreenSharing bool `json:"screenSharing"`
}

// InputConferenceRequest 会议请求
type InputConferenceRequest struct {
	UserId      string `json:"userId"`
	ClientId    string `json:"clientId"`
	Request     string `json:"request"`
	SessionId   int64  `json:"sessionId"`
	RoomId      string `json:"roomId"`
	Data        string `json:"data,omitempty"`
	Advance     bool   `json:"advance"`
}

// InputConferenceEvent 会议事件
type InputConferenceEvent struct {
	UserId      string `json:"userId"`
	ClientId    string `json:"clientId"`
	Event       string `json:"event"`
	SessionId   int64  `json:"sessionId"`
	RoomId      string `json:"roomId"`
	Data        string `json:"data,omitempty"`
}

// InputCreateConference 创建会议请求
type InputCreateConference struct {
	RoomId        string `json:"roomId"`               // 会议房间ID
	Description   string `json:"description,omitempty"` // 会议描述
	Pin           string `json:"pin,omitempty"`         // 会议密码
	MaxPublishers int    `json:"max_publishers"`        // 最大发布者数
	Bitrate       int    `json:"bitrate,omitempty"`     // 码率
	Advance       bool   `json:"advance,omitempty"`     // 是否高级模式
	Recording     bool   `json:"recording,omitempty"`   // 是否录制
	Permanent     bool   `json:"permanent,omitempty"`   // 是否永久会议
}

// InputDestroyConference 销毁会议请求
type InputDestroyConference struct {
	RoomId  string `json:"roomId"`
	Advance bool   `json:"advance"`
}

// InputConferenceRecording 会议录制控制请求
type InputConferenceRecording struct {
	RoomId    string `json:"roomId"`
	Recording bool   `json:"recording"`
	Advance   bool   `json:"advance"`
}

// InputStopRtpForward 停止 RTP 转发请求
type InputStopRtpForward struct {
	RoomId      string `json:"roomId"`
	PublisherId string `json:"publisherId"`
	StreamId    int64  `json:"streamId"`
}

// InputRtpForward RTP 转发请求
type InputRtpForward struct {
	RoomId      string `json:"roomId"`
	PublisherId string `json:"publisherId"`
	Host        string `json:"host"`
	AudioPort   int    `json:"audioPort"`
	AudioPt     int    `json:"audioPt"`
	VideoPort   int    `json:"videoPort"`
	VideoPt     int    `json:"videoPt"`
	VideoSsrc   int    `json:"videoSsrc"`
}

// InputCountOffset 数量和偏移量请求
type InputCountOffset struct {
	Count  int `json:"count"`
	Offset int `json:"offset"`
}

// PojoConferenceRoomId 会议房间ID请求
type PojoConferenceRoomId struct {
	RoomId  string `json:"roomId"`
	Advance bool   `json:"advance"`
}

// PojoConferenceCreate 会议创建请求
type PojoConferenceCreate struct {
	RoomId        string `json:"roomId"`
	Description   string `json:"description"`
	Pin           string `json:"pin"`
	MaxPublishers int    `json:"max_publishers"`
	Advance       bool   `json:"advance"`
	Bitrate       int    `json:"bitrate"`
	Recording     bool   `json:"recording"`
	Permanent     bool   `json:"permanent"`
}

// PojoConferenceRecording 会议录制请求
type PojoConferenceRecording struct {
	RoomId    string `json:"roomId"`
	Recording bool   `json:"recording"`
	Advance   bool   `json:"advance"`
}

// PojoConferenceRtpForwardReq RTP转发请求
type PojoConferenceRtpForwardReq struct {
	RoomId     string `json:"roomId"`
	UserId     string `json:"userId"`
	RtpHost    string `json:"rtpHost"`
	AudioPort  int    `json:"audioPort"`
	AudioPt    int    `json:"audioPt"`
	AudioSSRC  int64  `json:"audioSSRC"`
	VideoPort  int    `json:"videoPort"`
	VideoPt    int    `json:"videoPt"`
	VideoSSRC  int64  `json:"videoSSRC"`
}

// PojoConferenceStopRtpForwardReq 停止RTP转发请求
type PojoConferenceStopRtpForwardReq struct {
	RoomId   string `json:"roomId"`
	UserId   string `json:"userId"`
	StreamId int64  `json:"streamId"`
}
