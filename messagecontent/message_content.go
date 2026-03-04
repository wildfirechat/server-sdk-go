package messagecontent

import (
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/wildfirechat/server-sdk-go/pojos"
)

// MessageContentType 消息内容类型常量
const (
// 消息类型常量
	MessageContentType_Text                     = 1
	MessageContentType_Image                    = 2
	MessageContentType_Voice                    = 3
	MessageContentType_Location                 = 4
	MessageContentType_Video                    = 5
	MessageContentType_File                     = 6
	MessageContentType_Sticker                  = 7
	MessageContentType_Link                     = 8
	MessageContentType_Card                     = 10
	MessageContentType_Recall                   = 11
	MessageContentType_Tip                      = 12
	MessageContentType_Call_Start               = 400
	MessageContentType_Multi_Call_Ongoing       = 402
	MessageContentType_PTT_Sound                = 408
	MessageContentType_Delete                   = 413
	MessageContentType_NotDelivered             = 414
	MessageContentType_StreamText_Generating    = 501
	MessageContentType_StreamText_Generated     = 502
	MessageContentType_RichNotification         = 600
	MessageContentType_Articles                 = 601
)

// MessageContent 消息内容接口
type MessageContent interface {
	Encode() *pojos.MessagePayload
	Decode(payload *pojos.MessagePayload) error
	GetType() int
}

// BaseMessageContent 基础消息内容
type BaseMessageContent struct {
	Type int
}

// GetType 获取消息类型
func (b *BaseMessageContent) GetType() int {
	return b.Type
}

// TextMessageContent 文本消息
type TextMessageContent struct {
	BaseMessageContent
	Text string
}

// NewTextMessageContent 创建文本消息
func NewTextMessageContent(text string) *TextMessageContent {
	return &TextMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Text},
		Text:               text,
	}
}

// Encode 编码为MessagePayload
func (t *TextMessageContent) Encode() *pojos.MessagePayload {
	return &pojos.MessagePayload{
		Type:              t.Type,
		SearchableContent: t.Text,
	}
}

// Decode 从MessagePayload解码
func (t *TextMessageContent) Decode(payload *pojos.MessagePayload) error {
	t.Type = payload.Type
	t.Text = payload.SearchableContent
	return nil
}

// ImageMessageContent 图片消息
type ImageMessageContent struct {
	BaseMessageContent
	ThumbnailBytes   []byte
	RemoteMediaUrl   string
	Width            int
	Height           int
}

// NewImageMessageContent 创建图片消息
func NewImageMessageContent() *ImageMessageContent {
	return &ImageMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Image},
	}
}

// Encode 编码为MessagePayload
func (i *ImageMessageContent) Encode() *pojos.MessagePayload {
	payload := &pojos.MessagePayload{
		Type:           i.Type,
		RemoteMediaUrl: i.RemoteMediaUrl,
	}
	if len(i.ThumbnailBytes) > 0 {
		payload.Base64edData = base64.StdEncoding.EncodeToString(i.ThumbnailBytes)
	}
	return payload
}

// Decode 从MessagePayload解码
func (i *ImageMessageContent) Decode(payload *pojos.MessagePayload) error {
	i.Type = payload.Type
	i.RemoteMediaUrl = payload.RemoteMediaUrl
	if payload.Base64edData != "" {
		data, err := base64.StdEncoding.DecodeString(payload.Base64edData)
		if err != nil {
			return err
		}
		i.ThumbnailBytes = data
	}
	return nil
}

// SoundMessageContent 语音消息
type SoundMessageContent struct {
	BaseMessageContent
	Duration       int
	RemoteMediaUrl string
}

// NewSoundMessageContent 创建语音消息
func NewSoundMessageContent() *SoundMessageContent {
	return &SoundMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Voice},
	}
}

// Encode 编码为MessagePayload
func (s *SoundMessageContent) Encode() *pojos.MessagePayload {
	return &pojos.MessagePayload{
		Type:           s.Type,
		RemoteMediaUrl: s.RemoteMediaUrl,
		Content:        string(rune(s.Duration)),
	}
}

// Decode 从MessagePayload解码
func (s *SoundMessageContent) Decode(payload *pojos.MessagePayload) error {
	s.Type = payload.Type
	s.RemoteMediaUrl = payload.RemoteMediaUrl
	if payload.Content != "" && len(payload.Content) > 0 {
		s.Duration = int(payload.Content[0])
	}
	return nil
}

// VideoMessageContent 视频消息
type VideoMessageContent struct {
	BaseMessageContent
	ThumbnailBytes []byte
	Duration       int
	RemoteMediaUrl string
}

// NewVideoMessageContent 创建视频消息
func NewVideoMessageContent() *VideoMessageContent {
	return &VideoMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Video},
	}
}

// Encode 编码为MessagePayload
func (v *VideoMessageContent) Encode() *pojos.MessagePayload {
	payload := &pojos.MessagePayload{
		Type:           v.Type,
		RemoteMediaUrl: v.RemoteMediaUrl,
	}
	if len(v.ThumbnailBytes) > 0 {
		payload.Base64edData = base64.StdEncoding.EncodeToString(v.ThumbnailBytes)
	}
	return payload
}

// Decode 从MessagePayload解码
func (v *VideoMessageContent) Decode(payload *pojos.MessagePayload) error {
	v.Type = payload.Type
	v.RemoteMediaUrl = payload.RemoteMediaUrl
	if payload.Base64edData != "" {
		data, err := base64.StdEncoding.DecodeString(payload.Base64edData)
		if err != nil {
			return err
		}
		v.ThumbnailBytes = data
	}
	return nil
}

// LocationMessageContent 位置消息
type LocationMessageContent struct {
	BaseMessageContent
	ThumbnailByte []byte
	Title         string
	Latitude      float64
	Longitude     float64
}

// NewLocationMessageContent 创建位置消息
func NewLocationMessageContent() *LocationMessageContent {
	return &LocationMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Location},
	}
}

// Encode 编码为MessagePayload
func (l *LocationMessageContent) Encode() *pojos.MessagePayload {
	payload := &pojos.MessagePayload{
		Type:              l.Type,
		SearchableContent: l.Title,
	}
	if len(l.ThumbnailByte) > 0 {
		payload.Base64edData = base64.StdEncoding.EncodeToString(l.ThumbnailByte)
	}
	return payload
}

// Decode 从MessagePayload解码
func (l *LocationMessageContent) Decode(payload *pojos.MessagePayload) error {
	l.Type = payload.Type
	l.Title = payload.SearchableContent
	if payload.Base64edData != "" {
		data, err := base64.StdEncoding.DecodeString(payload.Base64edData)
		if err != nil {
			return err
		}
		l.ThumbnailByte = data
	}
	return nil
}

// FileMessageContent 文件消息
type FileMessageContent struct {
	BaseMessageContent
	Name           string
	Size           int64
	RemoteMediaUrl string
}

// NewFileMessageContent 创建文件消息
func NewFileMessageContent() *FileMessageContent {
	return &FileMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_File},
	}
}

// Encode 编码为MessagePayload
func (f *FileMessageContent) Encode() *pojos.MessagePayload {
	return &pojos.MessagePayload{
		Type:              f.Type,
		SearchableContent: f.Name,
		Content:           fmt.Sprintf("%d", f.Size),
		RemoteMediaUrl:    f.RemoteMediaUrl,
	}
}

// Decode 从MessagePayload解码
func (f *FileMessageContent) Decode(payload *pojos.MessagePayload) error {
	f.Type = payload.Type
	f.Name = payload.SearchableContent
	f.RemoteMediaUrl = payload.RemoteMediaUrl
	return nil
}

// StickerMessageContent 动态表情消息
type StickerMessageContent struct {
	BaseMessageContent
	Width          int
	Height         int
	RemoteMediaUrl string
}

// NewStickerMessageContent 创建动态表情消息
func NewStickerMessageContent() *StickerMessageContent {
	return &StickerMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Sticker},
	}
}

// Encode 编码为MessagePayload
func (s *StickerMessageContent) Encode() *pojos.MessagePayload {
	return &pojos.MessagePayload{
		Type:           s.Type,
		RemoteMediaUrl: s.RemoteMediaUrl,
	}
}

// Decode 从MessagePayload解码
func (s *StickerMessageContent) Decode(payload *pojos.MessagePayload) error {
	s.Type = payload.Type
	s.RemoteMediaUrl = payload.RemoteMediaUrl
	return nil
}

// LinkMessageContent 链接消息
type LinkMessageContent struct {
	BaseMessageContent
	Title          string
	Url            string
	ThumbnailUrl   string
	ContentDigest  string
}

// NewLinkMessageContent 创建链接消息
func NewLinkMessageContent() *LinkMessageContent {
	return &LinkMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Link},
	}
}

// Encode 编码为MessagePayload
func (l *LinkMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]string{
		"title":         l.Title,
		"url":           l.Url,
		"thumbnailUrl":  l.ThumbnailUrl,
		"contentDigest": l.ContentDigest,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    l.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (l *LinkMessageContent) Decode(payload *pojos.MessagePayload) error {
	l.Type = payload.Type
	var content map[string]string
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	l.Title = content["title"]
	l.Url = content["url"]
	l.ThumbnailUrl = content["thumbnailUrl"]
	l.ContentDigest = content["contentDigest"]
	return nil
}

// CardMessageContent 名片消息
type CardMessageContent struct {
	BaseMessageContent
	TypeCard    int
	Target      string
	Name        string
	Portrait    string
	DisplayName string
	From        string
}

// NewCardMessageContent 创建名片消息
func NewCardMessageContent() *CardMessageContent {
	return &CardMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Card},
	}
}

// Encode 编码为MessagePayload
func (c *CardMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]interface{}{
		"type":        c.TypeCard,
		"target":      c.Target,
		"name":        c.Name,
		"portrait":    c.Portrait,
		"displayName": c.DisplayName,
		"from":        c.From,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    c.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (c *CardMessageContent) Decode(payload *pojos.MessagePayload) error {
	c.Type = payload.Type
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	if v, ok := content["type"].(float64); ok {
		c.TypeCard = int(v)
	}
	c.Target = content["target"].(string)
	c.Name = content["name"].(string)
	c.Portrait = content["portrait"].(string)
	c.DisplayName = content["displayName"].(string)
	c.From = content["from"].(string)
	return nil
}

// TipNotificationMessageContent 提醒消息
type TipNotificationMessageContent struct {
	BaseMessageContent
	Tip string
}

// NewTipNotificationMessageContent 创建提醒消息
func NewTipNotificationMessageContent(tip string) *TipNotificationMessageContent {
	return &TipNotificationMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Tip},
		Tip:                tip,
	}
}

// Encode 编码为MessagePayload
func (t *TipNotificationMessageContent) Encode() *pojos.MessagePayload {
	return &pojos.MessagePayload{
		Type:    t.Type,
		Content: t.Tip,
	}
}

// Decode 从MessagePayload解码
func (t *TipNotificationMessageContent) Decode(payload *pojos.MessagePayload) error {
	t.Type = payload.Type
	t.Tip = payload.Content
	return nil
}

// RecallMessageContent 撤回消息
type RecallMessageContent struct {
	BaseMessageContent
	Operator     string
	MessageUid   int64
	OriginalType int
}

// NewRecallMessageContent 创建撤回消息
func NewRecallMessageContent() *RecallMessageContent {
	return &RecallMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Recall},
	}
}

// Encode 编码为MessagePayload
func (r *RecallMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]interface{}{
		"operator":     r.Operator,
		"messageUid":   r.MessageUid,
		"originalType": r.OriginalType,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    r.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (r *RecallMessageContent) Decode(payload *pojos.MessagePayload) error {
	r.Type = payload.Type
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	r.Operator = content["operator"].(string)
	if v, ok := content["messageUid"].(float64); ok {
		r.MessageUid = int64(v)
	}
	if v, ok := content["originalType"].(float64); ok {
		r.OriginalType = int(v)
	}
	return nil
}

// RichNotificationMessageContent 富通知消息
type RichNotificationMessageContent struct {
	BaseMessageContent
	Title         string
	ContentDigest string
	Url           string
	Remark        string
	ExName        string
	AppId         string
	Items         []RichNotificationItem
}

// RichNotificationItem 富通知消息项
type RichNotificationItem struct {
	Key   string
	Value string
	Color string
}

// NewRichNotificationMessageContent 创建富通知消息
func NewRichNotificationMessageContent(title, contentDigest, url string) *RichNotificationMessageContent {
	return &RichNotificationMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_RichNotification},
		Title:              title,
		ContentDigest:      contentDigest,
		Url:                url,
		Items:              make([]RichNotificationItem, 0),
	}
}

// AddItem 添加富通知消息项
func (r *RichNotificationMessageContent) AddItem(key, value, color string) *RichNotificationMessageContent {
	r.Items = append(r.Items, RichNotificationItem{
		Key:   key,
		Value: value,
		Color: color,
	})
	return r
}

// SetRemark 设置备注
func (r *RichNotificationMessageContent) SetRemark(remark string) *RichNotificationMessageContent {
	r.Remark = remark
	return r
}

// SetExName 设置扩展名称
func (r *RichNotificationMessageContent) SetExName(exName string) *RichNotificationMessageContent {
	r.ExName = exName
	return r
}

// SetAppId 设置应用ID
func (r *RichNotificationMessageContent) SetAppId(appId string) *RichNotificationMessageContent {
	r.AppId = appId
	return r
}

// Encode 编码为MessagePayload
func (r *RichNotificationMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]interface{}{
		"title":         r.Title,
		"contentDigest": r.ContentDigest,
		"url":           r.Url,
		"remark":        r.Remark,
		"exName":        r.ExName,
		"appId":         r.AppId,
		"items":         r.Items,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    r.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (r *RichNotificationMessageContent) Decode(payload *pojos.MessagePayload) error {
	r.Type = payload.Type
	var content map[string]interface{}
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	r.Title = content["title"].(string)
	r.ContentDigest = content["contentDigest"].(string)
	r.Url = content["url"].(string)
	r.Remark = content["remark"].(string)
	r.ExName = content["exName"].(string)
	r.AppId = content["appId"].(string)
	return nil
}

// StreamTextGeneratingMessageContent 流式文本生成中消息
type StreamTextGeneratingMessageContent struct {
	BaseMessageContent
	Text     string
	StreamId string
}

// NewStreamTextGeneratingMessageContent 创建流式文本生成中消息
func NewStreamTextGeneratingMessageContent(text, streamId string) *StreamTextGeneratingMessageContent {
	return &StreamTextGeneratingMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_StreamText_Generating},
		Text:               text,
		StreamId:           streamId,
	}
}

// Encode 编码为MessagePayload
func (s *StreamTextGeneratingMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]string{
		"text":     s.Text,
		"streamId": s.StreamId,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    s.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (s *StreamTextGeneratingMessageContent) Decode(payload *pojos.MessagePayload) error {
	s.Type = payload.Type
	var content map[string]string
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	s.Text = content["text"]
	s.StreamId = content["streamId"]
	return nil
}

// StreamTextGeneratedMessageContent 流式文本生成完成消息
type StreamTextGeneratedMessageContent struct {
	BaseMessageContent
	Text     string
	StreamId string
}

// NewStreamTextGeneratedMessageContent 创建流式文本生成完成消息
func NewStreamTextGeneratedMessageContent(text, streamId string) *StreamTextGeneratedMessageContent {
	return &StreamTextGeneratedMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_StreamText_Generated},
		Text:               text,
		StreamId:           streamId,
	}
}

// Encode 编码为MessagePayload
func (s *StreamTextGeneratedMessageContent) Encode() *pojos.MessagePayload {
	content := map[string]string{
		"text":     s.Text,
		"streamId": s.StreamId,
	}
	contentBytes, _ := json.Marshal(content)
	return &pojos.MessagePayload{
		Type:    s.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (s *StreamTextGeneratedMessageContent) Decode(payload *pojos.MessagePayload) error {
	s.Type = payload.Type
	var content map[string]string
	if err := json.Unmarshal([]byte(payload.Content), &content); err != nil {
		return err
	}
	s.Text = content["text"]
	s.StreamId = content["streamId"]
	return nil
}

// Article 文章项
type Article struct {
	Title       string `json:"title"`
	Cover       string `json:"cover"`
	Digest      string `json:"digest"`
	Url         string `json:"url"`
	IsOriginal  bool   `json:"isOriginal"`
}

// ArticlesMessageContent 文章消息
type ArticlesMessageContent struct {
	BaseMessageContent
	Articles []Article
}

// NewArticlesMessageContent 创建文章消息
func NewArticlesMessageContent() *ArticlesMessageContent {
	return &ArticlesMessageContent{
		BaseMessageContent: BaseMessageContent{Type: MessageContentType_Articles},
		Articles:           make([]Article, 0),
	}
}

// AddArticle 添加文章
func (a *ArticlesMessageContent) AddArticle(cover, title, digest, url string, isOriginal bool) *ArticlesMessageContent {
	a.Articles = append(a.Articles, Article{
		Title:      title,
		Cover:      cover,
		Digest:     digest,
		Url:        url,
		IsOriginal: isOriginal,
	})
	return a
}

// Encode 编码为MessagePayload
func (a *ArticlesMessageContent) Encode() *pojos.MessagePayload {
	contentBytes, _ := json.Marshal(a.Articles)
	return &pojos.MessagePayload{
		Type:    a.Type,
		Content: string(contentBytes),
	}
}

// Decode 从MessagePayload解码
func (a *ArticlesMessageContent) Decode(payload *pojos.MessagePayload) error {
	a.Type = payload.Type
	return json.Unmarshal([]byte(payload.Content), &a.Articles)
}
