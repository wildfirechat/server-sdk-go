package pojos

// PojoGroupInfo 群组信息
type PojoGroupInfo struct {
	TargetId         string `json:"target_id"`
	Name             string `json:"name"`
	Portrait         string `json:"portrait,omitempty"`
	Owner            string `json:"owner"`
	Type             int    `json:"type"`
	Extra            string `json:"extra,omitempty"`
	MemberCount      int    `json:"member_count,omitempty"`
	MemberUpdateDt   int64  `json:"member_update_dt,omitempty"`
	UpdateDt         int64  `json:"update_dt,omitempty"`
	Mute             int    `json:"mute,omitempty"`
	JoinType         int    `json:"join_type,omitempty"`
	PrivateChat      int    `json:"private_chat,omitempty"`
	Searchable       int    `json:"searchable,omitempty"`
	MaxMemberCount   int    `json:"max_member_count,omitempty"`
	HistoryMessage   int    `json:"history_message,omitempty"`
	SuperGroup       bool   `json:"super_group,omitempty"`
	Deleted          bool   `json:"deleted,omitempty"`
}

// PojoGroupMember 群组成员信息
type PojoGroupMember struct {
	MemberId string `json:"member_id"`
	Alias    string `json:"alias,omitempty"`
	Extra    string `json:"extra,omitempty"`
	Type     int    `json:"type,omitempty"`
	UpdateDt int64  `json:"updateDt,omitempty"`
}

// PojoGroup 群组完整信息
type PojoGroup struct {
	GroupInfo PojoGroupInfo     `json:"group_info"`
	Members   []PojoGroupMember `json:"members"`
}

// InputCreateGroup 创建群组请求
type InputCreateGroup struct {
	Operator       string          `json:"operator"`
	Group          PojoGroup       `json:"group"`
	MemberExtra    string          `json:"member_extra,omitempty"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
}

// OutputCreateGroupResult 创建群组结果
type OutputCreateGroupResult struct {
	GroupId string `json:"groupId"`
}

// InputGetGroup 获取群组请求
type InputGetGroup struct {
	GroupId string `json:"groupId"`
}

// InputDismissGroup 解散群组请求
type InputDismissGroup struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
	MeshMessage    bool            `json:"meshMessage,omitempty"`
}

// InputTransferGroup 转让群组请求
type InputTransferGroup struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	NewOwner       string          `json:"new_owner"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
	MeshMessage    bool            `json:"meshMessage,omitempty"`
}

// InputModifyGroupInfo 修改群组信息请求
type InputModifyGroupInfo struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	Type           int             `json:"type"`
	Value          string          `json:"value"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
	MeshMessage    bool            `json:"meshMessage,omitempty"`
}

// OutputGroupMemberList 群组成员列表
type OutputGroupMemberList struct {
	Members []PojoGroupMember `json:"members"`
}

// InputGetGroupMember 获取群组成员请求
type InputGetGroupMember struct {
	GroupId  string `json:"groupId"`
	MemberId string `json:"memberId"`
}

// InputAddGroupMember 添加群组成员请求
type InputAddGroupMember struct {
	Operator       string            `json:"operator"`
	GroupId        string            `json:"group_id"`
	Members        []PojoGroupMember `json:"members"`
	MemberExtra    string            `json:"memberExtra,omitempty"`
	ToLines        []int             `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload   `json:"notify_message,omitempty"`
	MeshMessage    bool              `json:"meshMessage,omitempty"`
}

// InputSetGroupManager 设置群组管理员请求
type InputSetGroupManager struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	Members        []string        `json:"members"`
	IsManager      bool            `json:"is_manager"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
}

// InputMuteGroupMember 禁言群组成员请求
type InputMuteGroupMember struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	Members        []string        `json:"members"`
	IsManager      bool            `json:"is_manager"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
}

// InputKickoffGroupMember 踢出群组成员请求
type InputKickoffGroupMember struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	Members        []string        `json:"members"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
	MeshMessage    bool            `json:"meshMessage,omitempty"`
}

// InputQuitGroup 退出群组请求
type InputQuitGroup struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
	MeshMessage    bool            `json:"meshMessage,omitempty"`
}

// InputSetGroupMemberAlias 设置群组成员别名请求
type InputSetGroupMemberAlias struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	MemberId       string          `json:"memberId"`
	Alias          string          `json:"alias"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
}

// InputSetGroupMemberExtra 设置群组成员额外信息请求
type InputSetGroupMemberExtra struct {
	Operator       string          `json:"operator"`
	GroupId        string          `json:"group_id"`
	MemberId       string          `json:"memberId"`
	Extra          string          `json:"extra"`
	ToLines        []int           `json:"to_lines,omitempty"`
	NotifyMessage  *MessagePayload `json:"notify_message,omitempty"`
}

// OutputGroupIds 群组ID列表
type OutputGroupIds struct {
	GroupIds []string `json:"groupIds"`
}

// InputGetUserGroupByType 按类型获取用户群组请求
type InputGetUserGroupByType struct {
	UserId            string `json:"userId"`
	GroupMemberTypes []int  `json:"groupMemberTypes"`
}

// PojoGroupInfoList 群组信息列表
type PojoGroupInfoList struct {
	GroupInfoList []PojoGroupInfo `json:"groupInfoList"`
}

// OutputGetAlias 获取别名结果
type OutputGetAlias struct {
	Operator string `json:"operator"`
	TargetId string `json:"targetId"`
	Alias    string `json:"alias"`
}
