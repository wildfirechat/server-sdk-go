package wfc

import (
	"github.com/wildfirechat/server-sdk-go/utilities"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/pojos"
)

// SensitiveAdmin 敏感词管理类
type SensitiveAdmin struct{}

// NewSensitiveAdmin 创建敏感词管理实例
func NewSensitiveAdmin() *SensitiveAdmin {
	return &SensitiveAdmin{}
}

// AddSensitiveWords 添加敏感词
func (s *SensitiveAdmin) AddSensitiveWords(words []string) (*utilities.IMResult, error) {
	input := pojos.InputAddSensitive{
		Words: words,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Sensitive_Add, input)
}

// RemoveSensitiveWords 删除敏感词
func (s *SensitiveAdmin) RemoveSensitiveWords(words []string) (*utilities.IMResult, error) {
	input := pojos.InputRemoveSensitive{
		Words: words,
	}
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Sensitive_Del, input)
}

// QuerySensitiveWords 查询敏感词
func (s *SensitiveAdmin) QuerySensitiveWords() (*utilities.IMResult, error) {
	return utilities.GetAdminHttpUtils().HttpJsonPost(common.Sensitive_Query, nil)
}
