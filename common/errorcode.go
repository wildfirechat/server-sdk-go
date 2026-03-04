package common

// ErrorCode 定义了野火IM系统中所有可能的错误码
type ErrorCode struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e ErrorCode) Error() string {
	return e.Msg
}

func (e ErrorCode) GetCode() int {
	return e.Code
}

func (e ErrorCode) GetMsg() string {
	return e.Msg
}

// 从错误码获取ErrorCode
func FromCode(code int) ErrorCode {
	code = code & 0xff
	if ec, ok := errorCodeMap[code]; ok {
		return ec
	}
	return ERROR_CODE_SERVER_ERROR
}

var errorCodeMap = make(map[int]ErrorCode)

func init() {
	codes := []ErrorCode{
		ERROR_CODE_SUCCESS,
		ERROR_CODE_SECRECT_KEY_MISMATCH,
		ERROR_CODE_INVALID_DATA,
		ERROR_CODE_NODE_NOT_EXIST,
		ERROR_CODE_SERVER_ERROR,
		ERROR_CODE_NOT_MODIFIED,
		ERROR_CODE_TOKEN_ERROR,
		ERROR_CODE_KICKED_OFF,
		ERROR_CODE_USER_FORBIDDEN,
		ERROR_CODE_NOT_IN_GROUP,
		ERROR_CODE_INVALID_MESSAGE,
		ERROR_CODE_GROUP_ALREADY_EXIST,
		ERROR_CODE_ALREADY_IN_GROUP,
		ERROR_CODE_FRIEND_ALREADY_REQUEST,
		ERROR_CODE_FRIEND_REQUEST_BLOCKED,
		ERROR_CODE_FRIEND_REQUEST_EXPIRED,
		ERROR_CODE_NOT_IN_CHATROOM,
		ERROR_CODE_NOT_IN_CHANNEL,
		ERROR_CODE_NOT_LICENSED,
		ERROR_CODE_ALREADY_FRIENDS,
		ERROR_CODE_RECALL_TIME_EXPIRED,
		ERROR_CODE_LOCK_ALREADY_LOCKED,
		ERROR_CODE_NOT_YOUR_LOCKED,
		ERROR_CODE_ROBOT_NO_TOKEN,
		ERROR_CODE_WS_NOT_CONFIGURED_CORRECTLY,
		ERROR_CODE_TIME_INCONSISTENT,
		ERROR_CODE_MESSAGE_TOO_LARGE,
		ERROR_CODE_CONFERENCE_ROOM_NOT_EXIST,
		ERROR_CODE_CONFERENCE_SERVICE_NOT_AVAILABLE,
		ERROR_CODE_APPLICATION_TOKEN_ERROR_OR_TIMEOUT,
		ERROR_CODE_SECRET_CHAT_ACCEPTED_BY_OTHER_CLIENT,
		ERROR_CODE_SECRET_CHAT_SESSION_NOT_EXIST,
		ERROR_CODE_SECRET_CHAT_NOT_SESSION_CLIENT,
		ERROR_CODE_SECRET_CHAT_SESSION_NOT_READY,
		ERROR_CODE_SECRET_CHAT_SESSION_DESTROYED,
		ERROR_CODE_SECRET_CHAT_MO_DISABLED,
		ERROR_CODE_SECRET_CHAT_MT_DISABLED,
		ERROR_CODE_CONFERENCE_ERROR,
		ERROR_CODE_FUNCTION_DISABLED,
		ERROR_CODE_SERVER_BUSY,
		ERROR_CODE_PARTLY_SUCCESS,
		ERROR_CODE_OTHER_CLIENT_ALREADY_IN_CHATROOM,
		ERROR_CODE_CHANNEL_NO_EXIST,
		ERROR_CODE_CHANNEL_NO_SECRET,
		ERROR_CODE_USER_NOT_PREPARED,
		ERROR_CODE_API_NOT_SIGNED,
		ERROR_CODE_GROUP_EXCEED_MAX_MEMBER_COUNT,
		ERROR_CODE_GROUP_MUTED,
		ERROR_CODE_SENSITIVE_MATCHED,
		ERROR_CODE_SIGN_EXPIRED,
		ERROR_CODE_AUTH_FAILURE,
		ERROR_CODE_USER_BLOCKED,
		ERROR_CODE_IN_BLACK_LIST,
		ERROR_CODE_FORBIDDEN_SEND_MSG,
		ERROR_CODE_NOT_RIGHT,
		ERROR_CODE_TIMEOUT,
		ERROR_CODE_OVER_FREQUENCY,
		INVALID_PARAMETER,
		INVALID_ASYNC_HANDLING,
		ERROR_CODE_NOT_EXIST,
		ERROR_CODE_NOT_IMPLEMENT,
		ERROR_CODE_SUCCESS_GZIPED,
	}
	for _, ec := range codes {
		errorCodeMap[ec.Code] = ec
	}
}

// General error
var (
	ERROR_CODE_SUCCESS               = ErrorCode{0, "success"}
	ERROR_CODE_SECRECT_KEY_MISMATCH  = ErrorCode{1, "secrect key mismatch"}
	ERROR_CODE_INVALID_DATA          = ErrorCode{2, "invalid data"}
	ERROR_CODE_NODE_NOT_EXIST        = ErrorCode{3, "node not exist"}
	ERROR_CODE_SERVER_ERROR          = ErrorCode{4, "server error"}
	ERROR_CODE_NOT_MODIFIED          = ErrorCode{5, "not modified"}
	ERROR_CODE_TOKEN_ERROR           = ErrorCode{6, "token error"}
	ERROR_CODE_KICKED_OFF            = ErrorCode{7, "kicked off"}
	ERROR_CODE_USER_FORBIDDEN        = ErrorCode{8, "user forbidden"}
	ERROR_CODE_NOT_IN_GROUP          = ErrorCode{9, "not in group"}
	ERROR_CODE_INVALID_MESSAGE       = ErrorCode{10, "invalid message"}
	ERROR_CODE_GROUP_ALREADY_EXIST   = ErrorCode{11, "group already exist"}
	ERROR_CODE_ALREADY_IN_GROUP      = ErrorCode{12, "member already in group"}
	ERROR_CODE_FRIEND_ALREADY_REQUEST = ErrorCode{16, "already send request"}
	ERROR_CODE_FRIEND_REQUEST_BLOCKED = ErrorCode{18, "friend request blocked"}
	ERROR_CODE_FRIEND_REQUEST_EXPIRED = ErrorCode{19, "friend request expired"}
	ERROR_CODE_NOT_IN_CHATROOM       = ErrorCode{20, "not in chatroom"}
	ERROR_CODE_NOT_IN_CHANNEL        = ErrorCode{21, "not in channel"}
	ERROR_CODE_NOT_LICENSED          = ErrorCode{22, "not licensed"}
	ERROR_CODE_ALREADY_FRIENDS       = ErrorCode{23, "already friends"}
	ERROR_CODE_RECALL_TIME_EXPIRED   = ErrorCode{24, "time expired"}
	ERROR_CODE_LOCK_ALREADY_LOCKED   = ErrorCode{25, "already locked"}
	ERROR_CODE_NOT_YOUR_LOCKED       = ErrorCode{26, "unload failure, not your lock"}
	ERROR_CODE_ROBOT_NO_TOKEN        = ErrorCode{27, "robot no token"}
	ERROR_CODE_WS_NOT_CONFIGURED_CORRECTLY = ErrorCode{28, "ws not configured correctly"}
	ERROR_CODE_TIME_INCONSISTENT     = ErrorCode{30, "time inconsistent"}
	ERROR_CODE_MESSAGE_TOO_LARGE     = ErrorCode{35, "message too large"}
	ERROR_CODE_CONFERENCE_ROOM_NOT_EXIST = ErrorCode{60, "conference room not exist"}
	ERROR_CODE_CONFERENCE_SERVICE_NOT_AVAILABLE = ErrorCode{61, "conference service not available"}
	ERROR_CODE_APPLICATION_TOKEN_ERROR_OR_TIMEOUT = ErrorCode{70, "application token error or timeout"}
	ERROR_CODE_SECRET_CHAT_ACCEPTED_BY_OTHER_CLIENT = ErrorCode{81, "secret chat accepted by other client"}
	ERROR_CODE_SECRET_CHAT_SESSION_NOT_EXIST = ErrorCode{82, "secret chat session not exist"}
	ERROR_CODE_SECRET_CHAT_NOT_SESSION_CLIENT = ErrorCode{83, "not secret chat session client"}
	ERROR_CODE_SECRET_CHAT_SESSION_NOT_READY = ErrorCode{84, "secret chat session not ready"}
	ERROR_CODE_SECRET_CHAT_SESSION_DESTROYED = ErrorCode{85, "secret chat session destroyed"}
	ERROR_CODE_SECRET_CHAT_MO_DISABLED = ErrorCode{86, "origin side disable secret chat"}
	ERROR_CODE_SECRET_CHAT_MT_DISABLED = ErrorCode{87, "target side disable secret chat"}
	ERROR_CODE_CONFERENCE_ERROR      = ErrorCode{90, "Conference server response error"}
	ERROR_CODE_FUNCTION_DISABLED     = ErrorCode{220, "function disabled"}
	ERROR_CODE_SERVER_BUSY           = ErrorCode{221, "Server busy"}
	ERROR_CODE_PARTLY_SUCCESS        = ErrorCode{222, "Partly success"}
	ERROR_CODE_OTHER_CLIENT_ALREADY_IN_CHATROOM = ErrorCode{225, "other client already in chatroom"}
	ERROR_CODE_CHANNEL_NO_EXIST      = ErrorCode{236, "channel no exist"}
	ERROR_CODE_CHANNEL_NO_SECRET     = ErrorCode{237, "channel no secret"}
	ERROR_CODE_USER_NOT_PREPARED     = ErrorCode{238, "user not prepared"}
	ERROR_CODE_API_NOT_SIGNED        = ErrorCode{239, "api not signed or sign parameter not completion"}
	ERROR_CODE_GROUP_EXCEED_MAX_MEMBER_COUNT = ErrorCode{240, "group exceed max member count"}
	ERROR_CODE_GROUP_MUTED           = ErrorCode{241, "group is muted"}
	ERROR_CODE_SENSITIVE_MATCHED     = ErrorCode{242, "sensitive matched"}
	ERROR_CODE_SIGN_EXPIRED          = ErrorCode{243, "sign expired"}
	ERROR_CODE_AUTH_FAILURE          = ErrorCode{244, "auth failure"}
	ERROR_CODE_USER_BLOCKED          = ErrorCode{245, "user is blocked"}
	ERROR_CODE_IN_BLACK_LIST         = ErrorCode{246, "user in black list"}
	ERROR_CODE_FORBIDDEN_SEND_MSG    = ErrorCode{247, "forbidden send msg globally"}
	ERROR_CODE_NOT_RIGHT             = ErrorCode{248, "no right to operate"}
	ERROR_CODE_TIMEOUT               = ErrorCode{249, "timeout"}
	ERROR_CODE_OVER_FREQUENCY        = ErrorCode{250, "over frequency"}
	INVALID_PARAMETER                = ErrorCode{251, "Invalid parameter"}
	INVALID_ASYNC_HANDLING           = ErrorCode{252, "Async handling"}
	ERROR_CODE_NOT_EXIST             = ErrorCode{253, "not exist"}
	ERROR_CODE_NOT_IMPLEMENT         = ErrorCode{254, "not implement"}
	ERROR_CODE_SUCCESS_GZIPED        = ErrorCode{255, "success withe gzip response"}
)
