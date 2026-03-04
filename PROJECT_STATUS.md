# 野火IM Server SDK for Go - 项目状态

## 项目概述

本项目是野火IM Server SDK的Go语言实现，参考Java版本SDK进行开发，提供了完整的Admin API和Robot API功能。

## 项目结构

```
server-sdk.go/
├── admin_config.go          # SDK配置初始化
├── user_admin.go            # 用户管理
├── group_admin.go           # 群组管理
├── message_admin.go         # 消息管理
├── relation_admin.go        # 好友关系管理
├── channel_admin.go         # 频道管理
├── chatroom_admin.go        # 聊天室管理
├── conference_admin.go      # 会议管理
├── sensitive_admin.go       # 敏感词管理
├── general_admin.go         # 通用设置管理
├── mesh_admin.go           # Mesh多域互联管理
├── robot_service.go         # 机器人服务
├── channel_service_api.go   # 频道服务API
├── go.mod                   # Go模块定义
├── go.sum                   # Go依赖校验
├── README.md                # 使用文档
├── common/                  # 公共定义
│   ├── apipath.go          # API路径常量
│   └── errorcode.go        # 错误码定义
├── model/                   # 数据模型
│   └── imresult.go         # 结果封装
├── pojos/                   # 数据传输对象
│   ├── user.go             # 用户相关POJO
│   ├── group.go            # 群组相关POJO
│   ├── message.go          # 消息相关POJO
│   ├── channel.go          # 频道相关POJO
│   ├── chatroom.go         # 聊天室相关POJO
│   ├── relation.go         # 关系相关POJO
│   ├── conference.go       # 会议相关POJO
│   ├── sensitive.go        # 敏感词相关POJO
│   ├── system.go           # 系统设置POJO
│   ├── robot.go            # 机器人相关POJO
│   └── moments.go          # 朋友圈相关POJO
├── utilities/               # 工具类
│   ├── http_utils.go       # Admin HTTP工具
│   ├── robot_http_utils.go # Robot HTTP工具
│   ├── channel_http_utils.go # Channel HTTP工具
│   └── result_utils.go     # 结果处理工具
├── messagecontent/          # 消息内容类型
│   └── message_content.go  # 各种消息类型定义
├── proto/                   # Protocol Buffer定义
│   └── wfcmessage.pb.go    # 从Java项目复制的protobuf文件
└── example/                 # 示例程序
    ├── main.go             # 测试程序（参考Java Main.java）
    ├── type_helper.go      # 类型辅助函数
    └── go.mod              # 示例程序模块定义
```

## 编译和测试

### 编译 SDK

```bash
# 克隆项目后，进入项目目录
cd server-sdk.go

# 下载依赖
go mod tidy

# 编译 SDK
go build ./...
```

### 运行测试

测试程序需要连接野火IM服务器，请确保服务器正常运行。

```bash
# 进入示例目录
cd example

# 运行测试（使用默认配置）
go run main.go

# 运行测试（使用自定义配置）
go run main.go http://localhost:18080 123456 http://localhost true true true
```

### 测试参数说明

| 参数 | 说明 | 默认值 |
|------|------|--------|
| 参数1 | Admin URL (管理接口地址) | http://localhost:18080 |
| 参数2 | Admin Secret (管理员密钥) | 123456 |
| 参数3 | IM URL (IM服务公开地址) | http://localhost |
| 参数4 | Commercial Server (是否商业版) | false |
| 参数5 | Advance VoIP (是否启用高级音视频) | false |

### 测试内容

测试程序会依次测试以下功能：

1. **User Admin** - 用户管理（创建、查询、封禁等）
2. **User Relation** - 好友关系管理
3. **Group Admin** - 群组管理
4. **Chatroom Admin** - 聊天室管理
5. **Message Admin** - 消息管理
6. **Message Content** - 消息内容编码
7. **Channel API** - 频道管理
8. **General Admin** - 通用设置
9. **Sensitive Admin** - 敏感词管理
10. **Device Admin** - 设备管理
11. **Conference Admin** - 会议管理
12. **Moments Admin** - 朋友圈管理
13. **Robot Service** - 机器人服务
14. **Robot Moments** - 机器人朋友圈
15. **Channel Service** - 频道服务

## 实现的功能

### Admin API

1. **UserAdmin** - 用户管理
   - 创建/更新/删除用户
   - 获取用户信息（按用户名、手机号、用户ID、邮箱）
   - 批量获取用户信息
   - 用户封禁/解封
   - 获取用户Token
   - 检查用户在线状态
   - 获取在线用户列表（商业版）
   - 设备管理（商业版）

2. **GroupAdmin** - 群组管理
   - 创建/解散群组
   - 获取群组信息
   - 群组成员管理（添加、移除、设置别名）
   - 群组管理员设置
   - 群组成员禁言/白名单
   - 获取用户群组列表

3. **MessageAdmin** - 消息管理
   - 发送消息（单聊、群聊）
   - 撤回消息
   - 删除消息
   - 更新消息内容
   - 广播消息
   - 群发消息
   - 获取消息已读状态

4. **RelationAdmin** - 好友关系管理
   - 发送好友请求
   - 获取好友列表
   - 设置/取消好友关系
   - 黑名单管理
   - 好友备注管理

5. **ChannelAdmin** - 频道管理
   - 创建/销毁频道
   - 获取频道信息
   - 关注/取消关注频道

6. **ChatroomAdmin** - 聊天室管理
   - 创建/销毁聊天室
   - 获取聊天室信息
   - 获取聊天室成员
   - 聊天室黑名单管理

7. **ConferenceAdmin** - 会议管理
   - 获取会议列表
   - 创建/销毁会议
   - 获取会议参与者
   - 会议录制控制

8. **SensitiveAdmin** - 敏感词管理
   - 添加/删除敏感词
   - 查询敏感词列表

9. **GeneralAdmin** - 通用管理
   - 系统设置管理
   - 用户设置管理
   - 健康检查
   - 频道管理（创建、销毁、获取信息、订阅）
   - 会话文件管理
   - 用户文件管理
   - 会话置顶管理
   - 客户信息获取

10. **MeshAdmin** - Mesh多域互联管理
    - 域管理（创建、获取、删除、列表、Ping）
    - 批量用户信息获取
    - 用户搜索
    - 跨域好友请求处理
    - 跨域消息发送/发布/撤回/更新
    - 跨域群组同步和管理
    - 跨域加群申请
    - 用户会议请求/事件

### Robot API

**RobotService** - 机器人服务
- 获取/更新机器人资料
- 设置/获取/删除回调地址
- 发送消息
- 撤回/更新消息
- 获取用户信息
- 群组管理
- 会议控制
- 朋友圈功能（如启用）

### Channel API

**ChannelServiceApi** - 频道服务API
- 获取/修改频道信息
- 修改频道菜单
- 发送/撤回消息
- 订阅/取消订阅管理
- 获取订阅者列表
- 应用签名获取
- 通过授权码获取用户信息

### Mesh API

**MeshAdmin** - Mesh多域互联管理
- 域管理（创建、获取、删除、列表、Ping）
- 批量用户信息获取
- 用户搜索
- 跨域好友请求处理
- 跨域消息发送/发布/撤回/更新
- 跨域群组同步和管理
- 跨域加群申请
- 用户会议请求/事件

### 消息内容类型

支持的消息类型：
- 文本消息 (TextMessageContent)
- 图片消息 (ImageMessageContent)
- 语音消息 (SoundMessageContent)
- 视频消息 (VideoMessageContent)
- 位置消息 (LocationMessageContent)
- 文件消息 (FileMessageContent)
- 动态表情消息 (StickerMessageContent)
- 链接消息 (LinkMessageContent)
- 名片消息 (CardMessageContent)
- 提醒消息 (TipNotificationMessageContent)
- 撤回消息 (RecallMessageContent)
- 富通知消息 (RichNotificationMessageContent)
- 流式文本消息 (StreamTextGenerating/StreamTextGenerated)

## 技术说明

### 泛型使用限制

由于Go语言的限制，方法（receiver function）不能有自己的类型参数。因此，HTTP工具类返回通用的 `*IMResult`，其中 `Result` 字段为 `interface{}` 类型。

用户可以通过类型断言或工具函数将 `Result` 转换为具体的类型：

```go
result, err := userAdmin.GetUserByUserId("user123")
if err != nil {
    // 处理错误
}

// 类型断言
userInfo := result.Result.(map[string]interface{})
userId := userInfo["userId"].(string)
```

### HTTP签名

SDK自动处理HTTP请求签名：
1. 生成随机nonce
2. 获取当前时间戳
3. 计算SHA1签名: `nonce|secret|timestamp`
4. 添加请求头: nonce, timestamp, sign

### 连接池

SDK使用Go标准库的 `http.Client`，支持：
- 连接复用
- 请求超时控制
- 自动重试（最多3次）

## 使用示例

### 初始化SDK

```go
import wfc "github.com/wildfirechat/server-sdk-go"

func main() {
    // 初始化Admin SDK
    wfc.InitAdmin("http://localhost:18080", "123456")
}
```

### 创建用户

```go
userAdmin := wfc.NewUserAdmin()

userInfo := pojos.InputOutputUserInfo{
    UserId:      "user123",
    Name:        "testuser",
    Mobile:      "13800138000",
    DisplayName: "测试用户",
}

result, err := userAdmin.CreateUser(userInfo)
if err != nil {
    panic(err)
}

if result.IsSuccess() {
    fmt.Println("创建用户成功")
}
```

### 发送消息

```go
messageAdmin := wfc.NewMessageAdmin()

conversation := pojos.Conversation{
    Target: "user2",
    Type:   0, // 单聊
}

textMessage := messagecontent.NewTextMessageContent("Hello!")
payload := textMessage.Encode()

result, err := messageAdmin.SendMessage("user1", conversation, *payload)
if err != nil {
    panic(err)
}
```

## 已知问题

1. **泛型限制**：由于Go方法不支持类型参数，返回结果需要类型断言
2. **网络依赖**：首次运行需要下载依赖包（google.golang.org/protobuf）
3. **Protobuf文件**：proto/wfcmessage.pb.go 是从Java项目复制，如需使用需要确保版本匹配

## 后续优化建议

1. 添加完整的单元测试
2. 添加接口类型断言辅助函数
3. 支持Context上下文控制（超时、取消）
4. 添加日志记录功能
5. 支持连接池配置（连接数、超时时间）
6. 添加重试策略配置
7. 支持HTTP代理配置

## 参考文档

- [野火IM官方文档](https://docs.wildfirechat.cn)
- [Java SDK源码](../server/sdk/)
- [野火IM Server API文档](https://docs.wildfirechat.cn/server/admin_api/)
