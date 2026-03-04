package pojos

// SensitiveWord 敏感词 - 用于查询结果
type SensitiveWord struct {
	Word string `json:"word"`
	Type int    `json:"type,omitempty"`
}

// InputAddSensitive 添加敏感词请求 - Java期望字符串数组
type InputAddSensitive struct {
	Words []string `json:"words"`
}

// InputRemoveSensitive 删除敏感词请求
type InputRemoveSensitive struct {
	Words []string `json:"words"`
}

// OutputSensitiveWords 敏感词列表
type OutputSensitiveWords struct {
	Words []SensitiveWord `json:"words"`
}
