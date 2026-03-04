package pojos

// InputOutputUserInfo 用户输入输出信息
type InputOutputUserInfo struct {
	UserId      string `json:"userId,omitempty"`
	Name        string `json:"name,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	Portrait    string `json:"portrait,omitempty"`
	Mobile      string `json:"mobile,omitempty"`
	Email       string `json:"email,omitempty"`
	Address     string `json:"address,omitempty"`
	Company     string `json:"company,omitempty"`
	Extra       string `json:"extra,omitempty"`
	Gender      int    `json:"gender,omitempty"`
}

// InputGetUserInfo 获取用户信息请求
type InputGetUserInfo struct {
	UserId         string `json:"userId,omitempty"`
	Name           string `json:"name,omitempty"`
	Mobile         string `json:"mobile,omitempty"`
	IncludeDeleted bool   `json:"includeDeleted,omitempty"`
}

// OutputCreateUser 创建用户结果
type OutputCreateUser struct {
	UserId string `json:"userId"`
	Name   string `json:"name"`
}

// OutputUserInfoList 用户信息列表
type OutputUserInfoList struct {
	UserInfoList []InputOutputUserInfo `json:"userInfoList"`
}

// OutputGetUserList 获取用户列表结果
type OutputGetUserList struct {
	UserList []InputOutputUserInfo `json:"userList"`
}

// InputCreateRobot 创建机器人请求
type InputCreateRobot struct {
	UserId      string `json:"userId"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Portrait    string `json:"portrait,omitempty"`
	Secret      string `json:"secret"`
	Callback    string `json:"callback,omitempty"`
	Owner       string `json:"owner,omitempty"`
}

// OutputCreateRobot 创建机器人结果
type OutputCreateRobot struct {
	UserId string `json:"userId"`
	Token  string `json:"token"`
}

// OutputRobot 机器人信息
type OutputRobot struct {
	UserId      string `json:"userId"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Portrait    string `json:"portrait"`
	Callback    string `json:"callback"`
	Owner       string `json:"owner"`
	Secret      string `json:"secret"`
}

// InputRobotId 机器人ID请求
type InputRobotId struct {
	RobotId string `json:"robotId"`
}

// InputUserId 用户ID请求
type InputUserId struct {
	UserId string `json:"userId"`
}

// InputDestroyUser 销毁用户请求
type InputDestroyUser struct {
	UserId string `json:"userId"`
}

// InputGetToken 获取Token请求
type InputGetToken struct {
	UserId   string `json:"userId"`
	ClientId string `json:"clientId"`
	Platform int    `json:"platform"`
}

// OutputGetIMTokenData 获取IM Token结果
type OutputGetIMTokenData struct {
	Token      string `json:"token"`
	UserId     string `json:"userId"`
	Registered bool   `json:"registered"`
}

// InputOutputUserBlockStatus 用户封禁状态
type InputOutputUserBlockStatus struct {
	UserId string `json:"userId"`
	Status int    `json:"status"`
}

// OutputUserStatus 用户状态
type OutputUserStatus struct {
	Status int `json:"status"`
}

// OutputUserBlockStatusList 用户封禁状态列表
type OutputUserBlockStatusList struct {
	StatusList []InputOutputUserBlockStatus `json:"statusList"`
}

// OutputCheckUserOnline 用户在线状态检查结果
type OutputCheckUserOnline struct {
	Sessions []UserSession `json:"sessions"`
}

// UserSession 用户会话信息
type UserSession struct {
	UserId      string `json:"userId"`
	ClientId    string `json:"clientId"`
	Platform    int    `json:"platform"`
	Online      bool   `json:"online"`
	LastSeen    int64  `json:"lastSeen"`
	ServerIp    string `json:"serverIp"`
	ServerPort  int    `json:"serverPort"`
	Desc        string `json:"desc"`
}

// InputUpdateUserInfo 更新用户信息请求
type InputUpdateUserInfo struct {
	Flag     int                 `json:"flag"`
	UserInfo InputOutputUserInfo `json:"userInfo"`
}

// GetOnlineUserCountResult 获取在线用户数量结果
type GetOnlineUserCountResult struct {
	Count int `json:"count"`
}

// GetOnlineUserRequest 获取在线用户列表请求
type GetOnlineUserRequest struct {
	NodeId int `json:"nodeId"`
	Offset int `json:"offset"`
	Count  int `json:"count"`
}

// GetOnlineUserResult 获取在线用户列表结果
type GetOnlineUserResult struct {
	UserList []string `json:"userList"`
}

// GetUserSessionResult 获取用户会话结果
type GetUserSessionResult struct {
	Sessions []UserSession `json:"sessions"`
}

// InputCreateDevice 创建设备请求
type InputCreateDevice struct {
	DeviceId string   `json:"deviceId"`
	Name     string   `json:"name,omitempty"`
	Extra    string   `json:"extra,omitempty"`
	Owners   []string `json:"owners,omitempty"`
}

// OutputCreateDevice 创建设备结果
type OutputCreateDevice struct {
	DeviceId string `json:"deviceId"`
	Token    string `json:"token"`
}

// InputDeviceId 设备ID请求
type InputDeviceId struct {
	DeviceId string `json:"deviceId"`
}

// OutputDevice 设备信息
type OutputDevice struct {
	DeviceId string `json:"deviceId"`
	Name     string `json:"name"`
	Extra    string `json:"extra"`
}

// OutputDeviceList 设备列表
type OutputDeviceList struct {
	Devices []OutputDevice `json:"devices"`
}

// InputApplicationGetUserInfo 应用获取用户信息请求
type InputApplicationGetUserInfo struct {
	AuthCode string `json:"authCode"`
}

// OutputApplicationUserInfo 应用获取用户信息结果
type OutputApplicationUserInfo struct {
	UserId      string `json:"userId"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	Portrait    string `json:"portrait"`
	Mobile      string `json:"mobile"`
	Email       string `json:"email"`
	Extra       string `json:"extra"`
}

// InputGetUserList 获取用户列表请求
type InputGetUserList struct {
	Count  int `json:"count"`
	Offset int `json:"offset"`
}

// OutputStringList 字符串列表结果
type OutputStringList struct {
	List []string `json:"list"`
}

// StringPairPojo 字符串对
type StringPairPojo struct {
	First  string `json:"first"`
	Second string `json:"second"`
}
