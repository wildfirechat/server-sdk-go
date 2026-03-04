package wfc

import (
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/utilities"
)

// ConferenceAdmin 会议管理类
type ConferenceAdmin struct{}

// NewConferenceAdmin 创建会议管理实例
func NewConferenceAdmin() *ConferenceAdmin {
	return &ConferenceAdmin{}
}

// ListConferences 获取会议列表（分页）
func (c *ConferenceAdmin) ListConferences(count, offset int) (*utilities.IMResult, error) {
	input := pojos.InputCountOffset{
		Count:  count,
		Offset: offset,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_List, input)
}

// GetConferenceList 获取会议列表（分页）- ListConferences的别名
func (c *ConferenceAdmin) GetConferenceList(limit int, offset int) (*utilities.IMResult, error) {
	return c.ListConferences(limit, offset)
}

// ExistsConferences 检查会议是否存在
func (c *ConferenceAdmin) ExistsConferences(conferenceId string) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRoomId{
		RoomId:  conferenceId,
		Advance: false,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Exist, input)
}

// CheckConferenceExist 检查会议是否存在 - ExistsConferences的别名
func (c *ConferenceAdmin) CheckConferenceExist(roomId string) (*utilities.IMResult, error) {
	return c.ExistsConferences(roomId)
}

// ListParticipants 获取会议参与者列表
func (c *ConferenceAdmin) ListParticipants(roomId string, advance bool) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRoomId{
		RoomId:  roomId,
		Advance: advance,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_List_Participant, input)
}

// GetConferenceParticipants 获取会议参与者列表 - ListParticipants的别名
func (c *ConferenceAdmin) GetConferenceParticipants(roomId string, advance bool) (*utilities.IMResult, error) {
	return c.ListParticipants(roomId, advance)
}

// CreateRoom 创建会议房间
func (c *ConferenceAdmin) CreateRoom(roomId, description, pin string, maxPublisher int, advance bool, bitrate int, recording, permanent bool) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceCreate{
		RoomId:       roomId,
		Description:  description,
		Pin:          pin,
		MaxPublishers: maxPublisher,
		Advance:      advance,
		Bitrate:      bitrate,
		Recording:    recording,
		Permanent:    permanent,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Create, input)
}

// CreateConference 创建会议 - CreateRoom的别名
func (c *ConferenceAdmin) CreateConference(input pojos.InputCreateConference) (*utilities.IMResult, error) {
	return c.CreateRoom(input.RoomId, input.Description, input.Pin, input.MaxPublishers, input.Advance, input.Bitrate, input.Recording, input.Permanent)
}

// EnableRecording 启用或禁用会议录制
func (c *ConferenceAdmin) EnableRecording(roomId string, advance, recording bool) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRecording{
		RoomId:    roomId,
		Recording: recording,
		Advance:   advance,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Recording, input)
}

// SetConferenceRecording 设置会议录制状态 - EnableRecording的别名
func (c *ConferenceAdmin) SetConferenceRecording(roomId string, recording bool, advance bool) (*utilities.IMResult, error) {
	return c.EnableRecording(roomId, advance, recording)
}

// Destroy 销毁会议房间
func (c *ConferenceAdmin) Destroy(roomId string, advance bool) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRoomId{
		RoomId:  roomId,
		Advance: advance,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Destroy, input)
}

// DestroyConference 销毁会议 - Destroy的别名
func (c *ConferenceAdmin) DestroyConference(roomId string, advance bool) (*utilities.IMResult, error) {
	return c.Destroy(roomId, advance)
}

// RtpForward RTP转发
func (c *ConferenceAdmin) RtpForward(roomId, userId, rtpHost string, audioPort, audioPt int, audioSSRC int64, videoPort, videoPt int, videoSSRC int64) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRtpForwardReq{
		RoomId:     roomId,
		UserId:     userId,
		RtpHost:    rtpHost,
		AudioPort:  audioPort,
		AudioPt:    audioPt,
		AudioSSRC:  audioSSRC,
		VideoPort:  videoPort,
		VideoPt:    videoPt,
		VideoSSRC:  videoSSRC,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Rtp_Forward, input)
}

// StopRtpForward 停止RTP转发
func (c *ConferenceAdmin) StopRtpForward(roomId, userId string, streamId int64) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceStopRtpForwardReq{
		RoomId:  roomId,
		UserId:  userId,
		StreamId: streamId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_Stop_Rtp, input)
}

// ListRtpForwarders 获取RTP转发列表
func (c *ConferenceAdmin) ListRtpForwarders(roomId string) (*utilities.IMResult, error) {
	input := pojos.PojoConferenceRoomId{
		RoomId: roomId,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Conference_List_Rtp, input)
}
