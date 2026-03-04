package main

import (
	"encoding/json"
	"strconv"

	"github.com/wildfirechat/server-sdk-go/pojos"
)

// Helper functions for type assertion
// 注意：由于 utilities/http_utils.go 使用了 UseNumber()，
// 数字类型会被解析为 json.Number 而不是 float64

func getString(m interface{}, key string) string {
	if m == nil {
		return ""
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm[key]; ok {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

func getInt(m interface{}, key string) int {
	if m == nil {
		return 0
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm[key]; ok {
			switch val := v.(type) {
			case json.Number:
				if i, err := strconv.Atoi(string(val)); err == nil {
					return i
				}
			case float64:
				return int(val)
			}
		}
	}
	return 0
}

func getInt64(m interface{}, key string) int64 {
	if m == nil {
		return 0
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm[key]; ok {
			switch val := v.(type) {
			case json.Number:
				if i, err := val.Int64(); err == nil {
					return i
				}
			case float64:
				return int64(val)
			case int64:
				return val
			}
		}
	}
	return 0
}

func getStringSlice(m interface{}, key string) []string {
	if m == nil {
		return nil
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm[key]; ok {
			if arr, ok := v.([]interface{}); ok {
				result := make([]string, 0, len(arr))
				for _, item := range arr {
					if s, ok := item.(string); ok {
						result = append(result, s)
					}
				}
				return result
			}
		}
	}
	return nil
}

// ConferenceInfo 简化的会议信息结构
type ConferenceInfo struct {
	RoomId  string
	Advance bool
}

// getConferenceList 从结果中解析会议列表
func getConferenceList(m interface{}) []ConferenceInfo {
	if m == nil {
		return nil
	}
	if mm, ok := m.(map[string]interface{}); ok {
		// 尝试获取 conferenceInfoList 字段
		if v, ok := mm["conferenceInfoList"]; ok {
			if arr, ok := v.([]interface{}); ok {
				result := make([]ConferenceInfo, 0, len(arr))
				for _, item := range arr {
					if confMap, ok := item.(map[string]interface{}); ok {
						conf := ConferenceInfo{
							RoomId:  getString(confMap, "roomId"),
							Advance: getBool(confMap, "advance"),
						}
						result = append(result, conf)
					}
				}
				return result
			}
		}
	}
	return nil
}

func getBool(m interface{}, key string) bool {
	if m == nil {
		return false
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm[key]; ok {
			if b, ok := v.(bool); ok {
				return b
			}
		}
	}
	return false
}

// getDirectBool 获取直接的布尔值（不是从 map 中）
func getDirectBool(v interface{}) bool {
	if b, ok := v.(bool); ok {
		return b
	}
	return false
}

// getConferenceInfo 解析会议详情（用于需要完整会议信息的场景）
func getConferenceInfo(m interface{}) *pojos.ConferenceInfo {
	if m == nil {
		return nil
	}
	if mm, ok := m.(map[string]interface{}); ok {
		return &pojos.ConferenceInfo{
			ConferenceId:    getString(mm, "roomId"),
			Title:           getString(mm, "description"),
			Desc:            getString(mm, "description"),
			Portrait:        getString(mm, "portrait"),
			Owner:           getString(mm, "owner"),
			Pin:             getString(mm, "pin"),
			Type:            getInt(mm, "type"),
			AllowSwitchMode: getBool(mm, "allowSwitchMode"),
			Audience:        getBool(mm, "audience"),
			Advance:         getBool(mm, "advance"),
			MaxParticipants: getInt(mm, "max_publishers"),
			StartTime:       getInt64(mm, "startTime"),
			EndTime:         getInt64(mm, "endTime"),
			Status:          getInt(mm, "status"),
		}
	}
	return nil
}

// DeviceInfo 简化的设备信息
type DeviceInfo struct {
	DeviceId string
}

// getDeviceList 从结果中解析设备列表
func getDeviceList(m interface{}) []DeviceInfo {
	if m == nil {
		return nil
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm["devices"]; ok {
			if arr, ok := v.([]interface{}); ok {
				result := make([]DeviceInfo, 0, len(arr))
				for _, item := range arr {
					if deviceMap, ok := item.(map[string]interface{}); ok {
						result = append(result, DeviceInfo{
							DeviceId: getString(deviceMap, "deviceId"),
						})
					}
				}
				return result
			}
		}
	}
	return nil
}

// ChatroomBlacklistInfo 聊天室黑名单信息
type ChatroomBlacklistInfo struct {
	UserId string
	Status int
}

// getChatroomBlacklist 从结果中解析聊天室黑名单列表
func getChatroomBlacklist(m interface{}) []ChatroomBlacklistInfo {
	if m == nil {
		return nil
	}
	if mm, ok := m.(map[string]interface{}); ok {
		if v, ok := mm["infos"]; ok {
			if arr, ok := v.([]interface{}); ok {
				result := make([]ChatroomBlacklistInfo, 0, len(arr))
				for _, item := range arr {
					if infoMap, ok := item.(map[string]interface{}); ok {
						result = append(result, ChatroomBlacklistInfo{
							UserId: getString(infoMap, "userId"),
							Status: getInt(infoMap, "status"),
						})
					}
				}
				return result
			}
		}
	}
	return nil
}
