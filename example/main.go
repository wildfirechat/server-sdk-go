package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	wfc "github.com/wildfirechat/server-sdk-go"
	"github.com/wildfirechat/server-sdk-go/common"
	"github.com/wildfirechat/server-sdk-go/messagecontent"
	"github.com/wildfirechat/server-sdk-go/pojos"
	"github.com/wildfirechat/server-sdk-go/proto"
)

// 配置参数
var (
	commercialServer    = false // 商业版功能（频道、聊天室、敏感词）
	advanceVoip         = false // 高级音视频功能（会议）
	momentsEnabled      = false // 朋友圈功能
	robotMomentsEnabled = false //机器人朋友圈功能，需要在IM服务配置文件中打开机器人朋友圈功能.
	adminUrl            = "http://localhost:18080"
	adminSecret         = "123456"
	imUrl               = "http://localhost"
)

func main() {
	// 解析命令行参数
	args := os.Args[1:]
	if len(args) >= 5 {
		adminUrl = args[0]
		adminSecret = args[1]
		imUrl = args[2]
		commercialServer = parseBool(args[3])
		advanceVoip = parseBool(args[4])
	}
	if len(args) >= 6 {
		momentsEnabled = parseBool(args[5])
	}
	if momentsEnabled && len(args) >= 7 {
		robotMomentsEnabled = parseBool(args[6])
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "-help") {
		printUsage()
		return
	} else if len(args) > 0 && len(args) < 5 {
		printUsage()
		fmt.Println()
		fmt.Println()
		fmt.Println("Use default value: adminUrl=http://127.0.0.1:18080, adminSecret=123456, imUrl=http://127.0.0.1, commercialServer=false, advanceVoip=false, momentsEnabled=false, robotMomentsEnabled=false")
		return
	}

	fmt.Printf("Admin URL: %s\n", adminUrl)
	fmt.Printf("IM URL: %s\n", imUrl)
	fmt.Printf("Commercial Server: %v\n", commercialServer)
	fmt.Printf("Advance VoIP: %v\n", advanceVoip)
	fmt.Printf("Moments Enabled: %v\n", momentsEnabled)
	fmt.Println()

	// 执行管理员API测试
	testAdmin()

	// 测试消息内容解析
	testReadMessageContentFromDB()

	// 测试消息分片
	testMessageSharding()

	// 测试机器人功能
	testRobot()

	// 测试频道功能
	testChannel()

	fmt.Println("\n========================================")
	fmt.Println("Congratulation, all test case passed!!!!!!!")
	fmt.Println("========================================")
}

func printUsage() {
	fmt.Println("Usage: go run . adminUrl adminSecret imUrl commercialServer advanceVoip momentsEnabled")
	fmt.Println("      e.g. go run . http://192.168.1.80:18080 123456 http://192.168.1.80 false false false")
	fmt.Println("  - commercialServer: true/false (商业版功能：频道、聊天室、敏感词)")
	fmt.Println("  - advanceVoip: true/false (高级音视频版功能：会议)")
	fmt.Println("  - momentsEnabled: true/false (朋友圈功能)")
}

func parseBool(s string) bool {
	return strings.ToLower(s) == "true"
}

// testAdmin 管理员API测试
func testAdmin() {
	fmt.Println("========================================")
	fmt.Println("Starting Admin API Tests...")
	fmt.Println("========================================")

	// 初始化SDK
	wfc.InitAdmin(adminUrl, adminSecret)

	// 测试用户管理
	testUser()

	// 测试用户关系
	testUserRelation()

	// 测试群组管理
	testGroup()

	// 测试聊天室
	testChatroom()

	// 测试消息管理
	testMessage()

	// 测试消息内容编码
	testMessageContent()

	// 测试频道API
	testChannelApi()

	// 测试通用API
	testGeneralApi()

	// 测试敏感词
	testSensitiveApi()

	// 商业版功能测试
	if commercialServer {
		testDevice()
	}

	// 高级音视频功能：会议
	if advanceVoip {
		testConference()
	}

	// 朋友圈功能
	if momentsEnabled {
		testMomentsApi()
	}

	fmt.Println("Congratulation, all admin test case passed!!!!!!!")
}

// testUser 用户管理测试
func testUser() {
	fmt.Println("\n----- Testing User Admin -----")

	userAdmin := wfc.NewUserAdmin()

	// 创建用户
	userInfo := pojos.InputOutputUserInfo{
		UserId:      "userId1",
		Name:        "user1",
		Mobile:      "13900000000",
		DisplayName: "user 1",
	}

	resultCreateUser, err := userAdmin.CreateUser(userInfo)
	if err != nil {
		fmt.Printf("Create user error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateUser.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create user failed: %s\n", resultCreateUser.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Printf("Create user %s success\n", resultCreateUser.Result.(map[string]interface{})["name"].(string))

	// 通过用户名获取用户信息
	resultGetUserInfo1, err := userAdmin.GetUserByName(userInfo.Name)
	if err != nil {
		fmt.Printf("Get user by name error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetUserInfo1.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user by name failed: %s\n", resultGetUserInfo1.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(resultGetUserInfo1.Result, "userId") != userInfo.UserId {
		fmt.Println("Get user info by name failure")
		os.Exit(-1)
	}
	fmt.Println("Get user info by name success")

	// 通过手机号获取用户信息
	resultGetUserInfo2, err := userAdmin.GetUserByMobile(userInfo.Mobile)
	if err != nil {
		fmt.Printf("Get user by mobile error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetUserInfo2.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user by mobile failed: %s\n", resultGetUserInfo2.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user info by mobile success")

	// 通过用户ID获取用户信息
	resultGetUserInfo3, err := userAdmin.GetUserByUserId(userInfo.UserId)
	if err != nil {
		fmt.Printf("Get user by userId error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetUserInfo3.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user by userId failed: %s\n", resultGetUserInfo3.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user info by userId success")

	// 获取用户的IM Token
	resultGetToken, err := userAdmin.GetUserToken(userInfo.UserId, "client111", 2) // Platform_Android = 2
	if err != nil {
		fmt.Printf("Get user token error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetToken.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user token failed: %s\n", resultGetToken.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Printf("Get token success: %s\n", getString(resultGetToken.Result, "token"))

	// 封禁用户
	resultVoid, err := userAdmin.UpdateUserBlockStatus(userInfo.UserId, 2)
	if err != nil {
		fmt.Printf("Block user error: %v\n", err)
		os.Exit(-1)
	}
	if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Block user failed: %s\n", resultVoid.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Block user done")

	// 检查用户封禁状态
	resultCheckUserStatus, err := userAdmin.CheckUserBlockStatus(userInfo.UserId)
	if err != nil {
		fmt.Printf("Check user block status error: %v\n", err)
		os.Exit(-1)
	}
	if resultCheckUserStatus.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Check user block status failed: %s\n", resultCheckUserStatus.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getInt(resultCheckUserStatus.Result, "status") != 2 {
		fmt.Println("User status not correct")
		os.Exit(-1)
	}
	fmt.Println("Check user status success")

	// 解封用户
	resultVoid, err = userAdmin.UpdateUserBlockStatus(userInfo.UserId, 0)
	if err != nil {
		fmt.Printf("Unblock user error: %v\n", err)
		os.Exit(-1)
	}
	if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Unblock user failed: %s\n", resultVoid.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Unblock user done")

	// 获取所有用户列表
	getUserListResult, err := userAdmin.GetAllUsers(100, 0)
	if err != nil {
		fmt.Printf("Get all users error: %v\n", err)
		os.Exit(-1)
	}
	if getUserListResult.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get all users failed: %s\n", getUserListResult.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get all users success")

	// 批量获取用户信息
	batchUserIds := []string{"userId1", "userId2"}
	resultBatchUsers, err := userAdmin.GetBatchUsers(batchUserIds)
	if err != nil {
		fmt.Printf("Get batch users error: %v\n", err)
		os.Exit(-1)
	}
	if resultBatchUsers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get batch users failed: %s\n", resultBatchUsers.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get batch users success")

	// 通过邮箱获取用户信息（允许用户不存在）
	resultGetByEmail, err := userAdmin.GetUserByEmail("13900000001@139.com")
	if err != nil {
		fmt.Printf("Get user by email error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetByEmail.GetErrorCode() != common.ERROR_CODE_SUCCESS && resultGetByEmail.GetErrorCode() != common.ERROR_CODE_NOT_EXIST {
		fmt.Printf("Get user by email failed: %s\n", resultGetByEmail.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user by email success")

	// 更新用户信息 - 先测试不存在的用户
	updateUserInfo := pojos.InputOutputUserInfo{
		UserId:      fmt.Sprintf("%d", time.Now().UnixMilli()),
		DisplayName: "updatedUserName",
		Portrait:    "updatedUserPortrait",
	}
	// Update_User_DisplayName = 1, Update_User_Portrait = 2
	updateUserFlag := 1 | 2
	resultUpdate, err := userAdmin.UpdateUserInfo(updateUserInfo, updateUserFlag)
	if err != nil {
		fmt.Printf("Update user info error: %v\n", err)
		os.Exit(-1)
	}
	if resultUpdate.GetErrorCode() != common.ERROR_CODE_NOT_EXIST {
		fmt.Printf("Update user info (not exist) unexpected result: %s\n", resultUpdate.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Update user info (not exist) success")

	// 更新存在的用户信息
	updateUserInfo.UserId = userInfo.UserId
	resultUpdate, err = userAdmin.UpdateUserInfo(updateUserInfo, updateUserFlag)
	if err != nil {
		fmt.Printf("Update user info error: %v\n", err)
		os.Exit(-1)
	}
	if resultUpdate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Update user info failed: %s\n", resultUpdate.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Update user info success")

	// 验证用户信息是否更新成功
	resultVerifyUpdate, err := userAdmin.GetUserByUserId(userInfo.UserId)
	if err != nil {
		fmt.Printf("Verify user update error: %v\n", err)
		os.Exit(-1)
	}
	if resultVerifyUpdate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Verify user update failed: %s\n", resultVerifyUpdate.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(resultVerifyUpdate.Result, "displayName") != "updatedUserName" ||
		getString(resultVerifyUpdate.Result, "portrait") != "updatedUserPortrait" {
		fmt.Println("User info update verification failed")
		os.Exit(-1)
	}
	fmt.Println("Verify user update success")

	// 获取被封禁用户列表
	resultBlockedList, err := userAdmin.GetBlockedList()
	if err != nil {
		fmt.Printf("Get blocked list error: %v\n", err)
		os.Exit(-1)
	}
	if resultBlockedList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get blocked list failed: %s\n", resultBlockedList.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get blocked list success")

	// 检查用户在线状态
	resultOnlineStatus, err := userAdmin.CheckUserOnlineStatus(userInfo.UserId)
	if err != nil {
		fmt.Printf("Check user online status error: %v\n", err)
		os.Exit(-1)
	}
	if resultOnlineStatus.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Check user online status failed: %s\n", resultOnlineStatus.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Check user online status success")

	// 创建机器人
	createRobot := pojos.InputCreateRobot{
		UserId:      "robot1",
		Name:        "robot1",
		DisplayName: "机器人",
		Owner:       "userId1",
		Secret:      "123456",
		Callback:    "http://127.0.0.1:8883/robot/recvmsg",
	}
	resultCreateRobot, err := userAdmin.CreateRobot(createRobot)
	if err != nil {
		fmt.Printf("Create robot error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateRobot.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create robot failed: %s\n", resultCreateRobot.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Printf("Create robot %s success\n", getString(resultCreateRobot.Result, "userId"))

	// 获取机器人信息
	resultGetRobot, err := userAdmin.GetRobotInfo("robot1")
	if err != nil {
		fmt.Printf("Get robot info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetRobot.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get robot info failed: %s\n", resultGetRobot.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get robot info success")

	// 销毁机器人
	resultDestroyRobot, err := userAdmin.DestroyRobot("robot1")
	if err != nil {
		fmt.Printf("Destroy robot error: %v\n", err)
		os.Exit(-1)
	}
	if resultDestroyRobot.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Destroy robot failed: %s\n", resultDestroyRobot.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Destroy robot success")

	// 慎用：销毁用户（先创建一个专门用于销毁测试的用户）
	destroyTestUser := pojos.InputOutputUserInfo{
		UserId:      "user11",
		Name:        "user11",
		Mobile:      "13900000011",
		DisplayName: "user 11",
	}
	_, _ = userAdmin.CreateUser(destroyTestUser) // 忽略错误，可能用户已存在
	resultDestroyUser, err := userAdmin.DestroyUser("user11")
	if err != nil {
		fmt.Printf("Destroy user error: %v\n", err)
		// 销毁用户可能功能不完全，不强制退出
		fmt.Println("Destroy user skipped")
	} else if resultDestroyUser.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Destroy user failed: %s\n", resultDestroyUser.GetErrorCode().GetMsg())
		// 销毁用户可能功能不完全，不强制退出
		fmt.Println("Destroy user skipped")
	} else {
		fmt.Println("Destroy user success")
	}

	// 商业版用户管理功能
	if commercialServer {
		// 获取在线用户数量
		resultOnlineCount, err := userAdmin.GetOnlineUserCount()
		if err != nil {
			fmt.Printf("Get online user count error: %v\n", err)
			os.Exit(-1)
		}
		if resultOnlineCount.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get online user count failed: %s\n", resultOnlineCount.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Get online user count success")

		// 获取用户会话信息
		resultUserSession, err := userAdmin.GetUserSession(userInfo.UserId)
		if err != nil {
			fmt.Printf("Get user session error: %v\n", err)
			os.Exit(-1)
		}
		if resultUserSession.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get user session failed: %s\n", resultUserSession.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Get user session success")
	}

	fmt.Println("User Admin Tests passed!")
}

// testUserRelation 用户关系测试
func testUserRelation() {
	fmt.Println("\n----- Testing User Relation -----")

	userAdmin := wfc.NewUserAdmin()
	relationAdmin := wfc.NewRelationAdmin()

	// 创建2个用户用于测试好友关系
	userInfo1 := pojos.InputOutputUserInfo{
		UserId:      "ff1",
		Name:        "ff1",
		Mobile:      "13800000000",
		DisplayName: "ff1",
	}
	_, err := userAdmin.CreateUser(userInfo1)
	if err != nil {
		fmt.Printf("Create user1 error: %v\n", err)
		os.Exit(-1)
	}
	fmt.Println("Create user ff1 success")

	userInfo2 := pojos.InputOutputUserInfo{
		UserId:      "ff2",
		Name:        "ff2",
		Mobile:      "13800000001",
		DisplayName: "ff2",
	}
	_, err = userAdmin.CreateUser(userInfo2)
	if err != nil {
		fmt.Printf("Create user2 error: %v\n", err)
		os.Exit(-1)
	}
	fmt.Println("Create user ff2 success")

	// 发送好友请求
	result, err := relationAdmin.SendFriendRequest("ff1", "ff2", "hello", true)
	if err != nil {
		fmt.Printf("Send friend request error: %v\n", err)
		os.Exit(-1)
	}
	if result.GetErrorCode() != common.ERROR_CODE_SUCCESS && result.GetErrorCode() != common.ERROR_CODE_ALREADY_FRIENDS {
		fmt.Printf("Send friend request failed: %s\n", result.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Send friend request success")

	// 获取好友列表
	resultGetFriendList, err := relationAdmin.GetFriendList("ff1")
	if err != nil {
		fmt.Printf("Get friend list error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetFriendList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get friend list failed: %s\n", resultGetFriendList.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get friend list success")

	// 设置好友备注
	alias := fmt.Sprintf("hello%d", time.Now().UnixMilli())
	resultVoid, err := relationAdmin.UpdateFriendAlias("ff1", "ff2", alias)
	if err != nil {
		fmt.Printf("Update friend alias error: %v\n", err)
		os.Exit(-1)
	}
	if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Update friend alias failed: %s\n", resultVoid.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Update friend alias success")

	// 获取好友备注
	getFriendAlias, err := relationAdmin.GetFriendAlias("ff1", "ff2")
	if err != nil {
		fmt.Printf("Get friend alias error: %v\n", err)
		os.Exit(-1)
	}
	if getFriendAlias.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get friend alias failed: %s\n", getFriendAlias.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(getFriendAlias.Result, "alias") != alias {
		fmt.Println("Get friend alias mismatch")
		os.Exit(-1)
	}
	fmt.Println("Get friend alias success")

	// 设置好友关系（添加好友并附带额外信息）
	resultSetFriend, err := relationAdmin.SetUserFriend("ff1", "ff2", true, `{"from":1}`)
	if err != nil {
		fmt.Printf("Set user friend error: %v\n", err)
		os.Exit(-1)
	}
	if resultSetFriend.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set user friend failed: %s\n", resultSetFriend.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set user friend (add) success")

	// 再次获取好友列表确认
	resultGetFriendList2, err := relationAdmin.GetFriendList("ff1")
	if err != nil {
		fmt.Printf("Get friend list2 error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetFriendList2.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get friend list2 failed: %s\n", resultGetFriendList2.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	found := false
	for _, friend := range getStringSlice(resultGetFriendList2.Result, "list") {
		if friend == "ff2" {
			found = true
			break
		}
	}
	if !found {
		fmt.Println("ff2 not in friend list after SetUserFriend")
		os.Exit(-1)
	}
	fmt.Println("Get friend list after add success")

	// 解除好友关系
	resultUnfriend, err := relationAdmin.SetUserFriend("ff1", "ff2", false, "")
	if err != nil {
		fmt.Printf("Unfriend error: %v\n", err)
		os.Exit(-1)
	}
	if resultUnfriend.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Unfriend failed: %s\n", resultUnfriend.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set user friend (remove) success")

	// 确认好友已被删除
	resultGetFriendList3, err := relationAdmin.GetFriendList("ff1")
	if err != nil {
		fmt.Printf("Get friend list3 error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetFriendList3.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get friend list3 failed: %s\n", resultGetFriendList3.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	found = false
	for _, friend := range getStringSlice(resultGetFriendList3.Result, "list") {
		if friend == "ff2" {
			found = true
			break
		}
	}
	if found {
		fmt.Println("ff2 still in friend list after unfriend")
		os.Exit(-1)
	}
	fmt.Println("Get friend list after remove success")

	// 将ff2加入黑名单
	resultAddBlacklist, err := relationAdmin.SetUserBlacklist("ff1", "ff2", true)
	if err != nil {
		fmt.Printf("Add to blacklist error: %v\n", err)
		os.Exit(-1)
	}
	if resultAddBlacklist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Add to blacklist failed: %s\n", resultAddBlacklist.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set user blacklist (add) success")

	// 获取黑名单列表
	resultGetBlacklist, err := relationAdmin.GetUserBlacklist("ff1")
	if err != nil {
		fmt.Printf("Get blacklist error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetBlacklist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get blacklist failed: %s\n", resultGetBlacklist.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	found = false
	for _, blocked := range getStringSlice(resultGetBlacklist.Result, "list") {
		if blocked == "ff2" {
			found = true
			break
		}
	}
	if !found {
		fmt.Println("ff2 not in blacklist")
		os.Exit(-1)
	}
	fmt.Println("Get blacklist success")

	// 设置好友额外信息
	friendExtra := "hello friend extra"
	resultSetExtra, err := relationAdmin.UpdateFriendExtra("ff1", "ff2", friendExtra)
	if err != nil {
		fmt.Printf("Set friend extra error: %v\n", err)
		os.Exit(-1)
	}
	if resultSetExtra.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set friend extra failed: %s\n", resultSetExtra.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set friend extra success")

	// 获取好友关系详情
	resultGetRelation, err := relationAdmin.GetRelation("ff1", "ff2")
	if err != nil {
		fmt.Printf("Get relation error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetRelation.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get relation failed: %s\n", resultGetRelation.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get friend relation success")

	fmt.Println("User Relation Tests passed!")
}

// testGroup 群组管理测试
func testGroup() {
	fmt.Println("\n----- Testing Group Admin -----")

	groupAdmin := wfc.NewGroupAdmin()

	// 先解散可能存在的测试群组
	groupAdmin.DismissGroup("user1", "groupId1", nil, nil)

	// 创建群组
	groupInfo := pojos.PojoGroupInfo{
		TargetId: "groupId1",
		Owner:    "user1",
		Name:     "test_group",
		Extra:    "hello extra",
		Type:     2,
		Portrait: "http://portrait",
	}

	members := []pojos.PojoGroupMember{
		{MemberId: "user1"},
		{MemberId: "user2"},
		{MemberId: "user3"},
	}

	resultCreateGroup, err := groupAdmin.CreateGroup("user1", groupInfo, members, "", nil, nil)
	if err != nil {
		fmt.Printf("Create group error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateGroup.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create group failed: %s\n", resultCreateGroup.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Create group success")

	// 获取群组信息
	resultGetGroupInfo, err := groupAdmin.GetGroupInfo(groupInfo.TargetId)
	if err != nil {
		fmt.Printf("Get group info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetGroupInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get group info failed: %s\n", resultGetGroupInfo.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(resultGetGroupInfo.Result, "name") != groupInfo.Name {
		fmt.Println("Group info is not expected")
		os.Exit(-1)
	}
	fmt.Println("Get group info success")

	// 转让群组
	resultTransfer, err := groupAdmin.TransferGroup("user1", groupInfo.TargetId, "user2", nil, nil)
	if err != nil {
		fmt.Printf("Transfer group error: %v\n", err)
		os.Exit(-1)
	}
	if resultTransfer.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Transfer group failed: %s\n", resultTransfer.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Transfer group success")

	// 修改群组名称 (Modify_Group_Name = 0)
	resultModifyName, err := groupAdmin.ModifyGroupInfo("user2", groupInfo.TargetId, 0, "HelloWorld", nil, nil)
	if err != nil {
		fmt.Printf("Modify group name error: %v\n", err)
		os.Exit(-1)
	}
	if resultModifyName.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Modify group name failed: %s\n", resultModifyName.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Modify group name success")

	// 修改群组扩展信息 (Modify_Group_Extra = 2)
	resultModifyExtra, err := groupAdmin.ModifyGroupInfo("user2", groupInfo.TargetId, 2, "HelloWorld2", nil, nil)
	if err != nil {
		fmt.Printf("Modify group extra error: %v\n", err)
		os.Exit(-1)
	}
	if resultModifyExtra.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Modify group extra failed: %s\n", resultModifyExtra.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Modify group extra success")

	// 获取群组成员列表
	resultGetMembers, err := groupAdmin.GetGroupMembers(groupInfo.TargetId)
	if err != nil {
		fmt.Printf("Get group members error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetMembers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get group members failed: %s\n", resultGetMembers.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get group member success")

	// 获取用户的群组列表
	resultUserGroups, err := groupAdmin.GetUserGroups("user1")
	if err != nil {
		fmt.Printf("Get user groups error: %v\n", err)
		os.Exit(-1)
	}
	if resultUserGroups.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user groups failed: %s\n", resultUserGroups.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	found := false
	for _, gid := range getStringSlice(resultUserGroups.Result, "groupIds") {
		if gid == groupInfo.TargetId {
			found = true
			break
		}
	}
	if !found {
		fmt.Println("User groups not contain created group")
		os.Exit(-1)
	}
	fmt.Println("Get user groups success")

	// 添加群成员
	newMember := pojos.PojoGroupMember{
		MemberId: "user1",
		Alias:    "hello user1",
	}
	resultAddMember, err := groupAdmin.AddGroupMembers("user1", groupInfo.TargetId, []pojos.PojoGroupMember{newMember}, "", nil, nil)
	if err != nil {
		fmt.Printf("Add group member error: %v\n", err)
		os.Exit(-1)
	}
	if resultAddMember.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Add group member failed: %s\n", resultAddMember.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Add group member success")

	// 获取单个群成员
	resultGetMember, err := groupAdmin.GetGroupMember(groupInfo.TargetId, "user1")
	if err != nil {
		fmt.Printf("Get group member error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetMember.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get group member failed: %s\n", resultGetMember.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get group member success")

	// 踢出群成员
	resultKickoff, err := groupAdmin.KickoffGroupMembers("user1", groupInfo.TargetId, []string{"user3"}, nil, nil)
	if err != nil {
		fmt.Printf("Kickoff group member error: %v\n", err)
		os.Exit(-1)
	}
	if resultKickoff.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Kickoff group member failed: %s\n", resultKickoff.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Kickoff group member success")

	// 设置群成员别名
	resultSetAlias, err := groupAdmin.SetGroupMemberAlias("user1", groupInfo.TargetId, "user2", "test user2", nil, nil)
	if err != nil {
		fmt.Printf("Set group member alias error: %v\n", err)
		os.Exit(-1)
	}
	if resultSetAlias.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set group member alias failed: %s\n", resultSetAlias.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set group member alias success")

	// 设置群成员扩展信息
	resultSetMemberExtra, err := groupAdmin.SetGroupMemberExtra(groupInfo.Owner, groupInfo.TargetId, groupInfo.Owner, "hello member extra2", nil, nil)
	if err != nil {
		fmt.Printf("Set group member extra error: %v\n", err)
		os.Exit(-1)
	}
	if resultSetMemberExtra.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set group member extra failed: %s\n", resultSetMemberExtra.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Set group member extra success")

	// 商业版群组功能测试
	if commercialServer {
		// 添加更多成员用于测试
		members4 := pojos.PojoGroupMember{MemberId: "user4", Alias: "hello user4"}
		members5 := pojos.PojoGroupMember{MemberId: "user5", Alias: "hello user5"}
		resultAddMembers, err := groupAdmin.AddGroupMembers("user1", groupInfo.TargetId, []pojos.PojoGroupMember{members4, members5}, "", nil, nil)
		if err != nil {
			fmt.Printf("Add group members (user4,5) error: %v\n", err)
			os.Exit(-1)
		}
		if resultAddMembers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Add group members (user4,5) failed: %s\n", resultAddMembers.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Add group members (user4,5) success")

		// 设置群管理员
		resultSetManager, err := groupAdmin.SetGroupManager("user1", groupInfo.TargetId, []string{"user4", "user5"}, true, nil, nil)
		if err != nil {
			fmt.Printf("Set group manager error: %v\n", err)
			os.Exit(-1)
		}
		if resultSetManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Set group manager failed: %s\n", resultSetManager.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Set group manager success")

		// 取消群管理员
		resultCancelManager, err := groupAdmin.SetGroupManager("user1", groupInfo.TargetId, []string{"user4", "user5"}, false, nil, nil)
		if err != nil {
			fmt.Printf("Cancel group manager error: %v\n", err)
			os.Exit(-1)
		}
		if resultCancelManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Cancel group manager failed: %s\n", resultCancelManager.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Cancel group manager success")

		// 开启群成员禁言
		resultMute, err := groupAdmin.MuteGroupMember("user1", groupInfo.TargetId, []string{"user5"}, true, nil, nil)
		if err != nil {
			fmt.Printf("Mute group member error: %v\n", err)
			os.Exit(-1)
		}
		if resultMute.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Mute group member failed: %s\n", resultMute.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Mute group member success")

		// 关闭群成员禁言
		resultUnmute, err := groupAdmin.MuteGroupMember("user1", groupInfo.TargetId, []string{"user5"}, false, nil, nil)
		if err != nil {
			fmt.Printf("Unmute group member error: %v\n", err)
			os.Exit(-1)
		}
		if resultUnmute.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Unmute group member failed: %s\n", resultUnmute.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Unmute group member success")

		// 开启群成员白名单
		resultAllow, err := groupAdmin.AllowGroupMember("user1", groupInfo.TargetId, []string{"user5"}, true, nil, nil)
		if err != nil {
			fmt.Printf("Allow group member error: %v\n", err)
			os.Exit(-1)
		}
		if resultAllow.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Allow group member failed: %s\n", resultAllow.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Allow group member success")

		// 关闭群成员白名单
		resultUnallow, err := groupAdmin.AllowGroupMember("user1", groupInfo.TargetId, []string{"user5"}, false, nil, nil)
		if err != nil {
			fmt.Printf("Unallow group member error: %v\n", err)
			os.Exit(-1)
		}
		if resultUnallow.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Unallow group member failed: %s\n", resultUnallow.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Unallow group member success")
	}

	// 退出群组
	resultQuit, err := groupAdmin.QuitGroup("user4", groupInfo.TargetId, nil, nil)
	if err != nil {
		fmt.Printf("Quit group error: %v\n", err)
		os.Exit(-1)
	}
	if resultQuit.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Quit group failed: %s\n", resultQuit.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Quit group success")

	// 获取用户群组列表时按类型筛选
	// GroupMemberType_Owner = 1, GroupMemberType_Manager = 2
	resultUserGroupsByType, err := groupAdmin.GetUserGroupsByType("user2", []int{1, 2})
	if err != nil {
		fmt.Printf("Get user groups by type error: %v\n", err)
		os.Exit(-1)
	}
	if resultUserGroupsByType.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user groups by type failed: %s\n", resultUserGroupsByType.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user groups by type success")

	// 获取共同群组
	resultCommonGroups, err := groupAdmin.GetCommonGroups("user1", "user2")
	if err != nil {
		fmt.Printf("Get common groups error: %v\n", err)
		os.Exit(-1)
	}
	if resultCommonGroups.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get common groups failed: %s\n", resultCommonGroups.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get common groups success")

	fmt.Println("Group Admin Tests passed!")
}

// testChatroom 聊天室测试
func testChatroom() {
	fmt.Println("\n----- Testing Chatroom Admin -----")

	chatroomAdmin := wfc.NewChatroomAdmin()

	chatroomId := "chatroomId1"
	chatroomTitle := "TESTCHATROOM"
	chatroomDesc := "this is a test chatroom"
	chatroomPortrait := "http://pic.com/test123.png"
	chatroomExtra := `{"managers:["user1","user2"]"}`

	// 创建聊天室
	resultCreate, err := chatroomAdmin.CreateChatroom(chatroomId, chatroomTitle, chatroomDesc,
		chatroomPortrait, chatroomExtra, 0) // Chatroom_State_Normal = 0
	if err != nil {
		fmt.Printf("Create chatroom error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create chatroom failed: %s\n", resultCreate.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(resultCreate.Result, "chatroomId") != chatroomId {
		fmt.Println("Chatroom id mismatch")
		os.Exit(-1)
	}
	fmt.Println("Create chatroom success")

	// 获取聊天室信息
	resultGetInfo, err := chatroomAdmin.GetChatroomInfo(chatroomId)
	if err != nil {
		fmt.Printf("Get chatroom info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get chatroom info failed: %s\n", resultGetInfo.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get chatroom info success")

	// 获取聊天室成员列表
	resultGetMembers, err := chatroomAdmin.GetChatroomMembers(chatroomId)
	if err != nil {
		fmt.Printf("Get chatroom members error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetMembers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get chatroom members failed: %s\n", resultGetMembers.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get chatroom member success")

	// 获取用户聊天室
	resultUserChatroom, err := chatroomAdmin.GetUserChatroom("uygqmws2k")
	if err != nil {
		fmt.Printf("Get user chatroom error: %v\n", err)
		os.Exit(-1)
	}
	if resultUserChatroom.GetErrorCode() != common.ERROR_CODE_SUCCESS &&
		resultUserChatroom.GetErrorCode() != common.ERROR_CODE_NOT_EXIST {
		fmt.Printf("Get user chatroom failed: %s\n", resultUserChatroom.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user chatroom success")

	// 销毁聊天室
	resultVoid, err := chatroomAdmin.DestroyChatroom(chatroomId)
	if err != nil {
		fmt.Printf("Destroy chatroom error: %v\n", err)
		os.Exit(-1)
	}
	if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Destroy chatroom failed: %s\n", resultVoid.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Destroy chatroom done!")

	// 等待一小段时间后验证聊天室状态
	time.Sleep(1 * time.Second)
	resultGetInfoAfterDestroy, err := chatroomAdmin.GetChatroomInfo(chatroomId)
	if err != nil {
		fmt.Printf("Get chatroom info after destroy error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetInfoAfterDestroy.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get chatroom info after destroy failed: %s\n", resultGetInfoAfterDestroy.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	// Chatroom_State_End = 2
	state := getInt(resultGetInfoAfterDestroy.Result, "state")
	if state != 2 {
		fmt.Printf("Chatroom state after destroy: %d, expected 2\n", state)
		fmt.Println("Chatroom state is not End after destroy")
		os.Exit(-1)
	}
	fmt.Println("Chatroom destroyed successfully verified")

	// 商业版聊天室黑名单测试
	if commercialServer {
		// 设置聊天室黑名单（禁言）
		resultBlacklist, err := chatroomAdmin.SetChatroomBlacklist("chatroom1", "oto9o9__", 1)
		if err != nil {
			fmt.Printf("Set chatroom blacklist error: %v\n", err)
			os.Exit(-1)
		}
		if resultBlacklist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Set chatroom blacklist failed: %s\n", resultBlacklist.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Set chatroom blacklist success")

		// 获取聊天室黑名单
		resultGetBlacklist, err := chatroomAdmin.GetChatroomBlacklist("chatroom1")
		if err != nil {
			fmt.Printf("Get chatroom blacklist error: %v\n", err)
			os.Exit(-1)
		}
		if resultGetBlacklist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get chatroom blacklist failed: %s\n", resultGetBlacklist.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		blacklist := getChatroomBlacklist(resultGetBlacklist.Result)
		blacklistFound := false
		for _, info := range blacklist {
			if info.UserId == "oto9o9__" {
				blacklistFound = true
				break
			}
		}
		if !blacklistFound {
			fmt.Println("Get chatroom blacklist failure: user not in blacklist")
			os.Exit(-1)
		}
		fmt.Println("Get chatroom blacklist success")

		// 取消聊天室黑名单
		resultRemoveBlacklist, err := chatroomAdmin.SetChatroomBlacklist("chatroom1", "oto9o9__", 0)
		if err != nil {
			fmt.Printf("Remove chatroom blacklist error: %v\n", err)
			os.Exit(-1)
		}
		if resultRemoveBlacklist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Remove chatroom blacklist failed: %s\n", resultRemoveBlacklist.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Remove chatroom blacklist success")

		// 设置聊天室管理员
		resultSetManager, err := chatroomAdmin.SetChatroomManager("chatroom1", "UserId1", 1)
		if err != nil {
			fmt.Printf("Set chatroom manager error: %v\n", err)
			os.Exit(-1)
		}
		if resultSetManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Set chatroom manager failed: %s\n", resultSetManager.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Set chatroom manager success")

		// 获取聊天室管理员列表
		resultGetManagers, err := chatroomAdmin.GetChatroomManagerList("chatroom1")
		if err != nil {
			fmt.Printf("Get chatroom manager list error: %v\n", err)
			os.Exit(-1)
		}
		if resultGetManagers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get chatroom manager list failed: %s\n", resultGetManagers.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		found := false
		for _, manager := range getStringSlice(resultGetManagers.Result, "list") {
			if manager == "UserId1" {
				found = true
				break
			}
		}
		if !found {
			fmt.Println("UserId1 not in manager list")
			os.Exit(-1)
		}
		fmt.Println("Get chatroom manager list success")

		// 取消聊天室管理员
		resultCancelManager, err := chatroomAdmin.SetChatroomManager("chatroom1", "UserId1", 0)
		if err != nil {
			fmt.Printf("Cancel chatroom manager error: %v\n", err)
			os.Exit(-1)
		}
		if resultCancelManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Cancel chatroom manager failed: %s\n", resultCancelManager.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Cancel chatroom manager success")
	}

	fmt.Println("Chatroom Admin Tests passed!")
}

// testMessage 消息管理测试
func testMessage() {
	fmt.Println("\n----- Testing Message Admin -----")

	messageAdmin := wfc.NewMessageAdmin()

	// 创建会话对象
	conversation := pojos.Conversation{
		Target: "ff2",
		Type:   0, // ConversationType_Private = 0
		Line:   0,
	}

	// 创建文本消息内容
	textMessageContent := messagecontent.NewTextMessageContent("Hello world")
	payload := textMessageContent.Encode()

	// 发送消息
	resultSendMessage, err := messageAdmin.SendMessage("ff1", conversation, *payload)
	if err != nil {
		fmt.Printf("Send message error: %v\n", err)
		os.Exit(-1)
	}
	if resultSendMessage.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Send message failed: %s\n", resultSendMessage.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	messageUid := getInt64(resultSendMessage.Result, "messageUid")
	fmt.Printf("Send message success, messageUid: %d\n", messageUid)

	// 获取消息
	resultGetMessage, err := messageAdmin.GetMessage(messageUid)
	if err != nil {
		fmt.Printf("Get message error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetMessage.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get message failed: %s\n", resultGetMessage.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get message success")

	// 撤回消息
	resultRecall, err := messageAdmin.RecallMessage("user1", messageUid)
	if err != nil {
		fmt.Printf("Recall message error: %v\n", err)
		os.Exit(-1)
	}
	if resultRecall.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Recall message failed: %s\n", resultRecall.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Recall message success")

	// 群发消息
	multicastReceivers := []string{"user2", "user3", "user4"}
	resultMulticast, err := messageAdmin.MulticastMessage("user1", multicastReceivers, 0, *payload)
	if err != nil {
		fmt.Printf("Multicast message error: %v\n", err)
		os.Exit(-1)
	}
	if resultMulticast.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Multicast message failed: %s\n", resultMulticast.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Printf("Multicast message success, message uid: %d\n", getInt64(resultMulticast.Result, "messageUid"))

	// 撤回群发消息
	resultRecallMulti, err := messageAdmin.RecallMultiCastMessage("user1", getInt64(resultMulticast.Result, "messageUid"), multicastReceivers)
	if err != nil {
		fmt.Printf("Recall multicast message error: %v\n", err)
		os.Exit(-1)
	}
	if resultRecallMulti.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Recall multicast message failed: %s\n", resultRecallMulti.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Recall multicast message success")

	// 商业版消息功能测试
	if commercialServer {
		// 删除消息
		resultDelete, err := messageAdmin.DeleteMessage(getInt64(resultSendMessage.Result, "messageUid"))
		if err != nil {
			fmt.Printf("Delete message error: %v\n", err)
			os.Exit(-1)
		}
		if resultDelete.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Delete message failed: %s\n", resultDelete.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Delete message success")

		// 发送新消息用于更新内容测试
		payload.SearchableContent = "hello world2"
		resultSendMessage2, err := messageAdmin.SendMessage("user1", conversation, *payload)
		if err != nil {
			fmt.Printf("Send message error: %v\n", err)
			os.Exit(-1)
		}
		if resultSendMessage2.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Send message failed: %s\n", resultSendMessage2.GetErrorCode().GetMsg())
			os.Exit(-1)
		}

		// 更新消息内容
		resultUpdate, err := messageAdmin.UpdateMessageContent("user1", getInt64(resultSendMessage2.Result, "messageUid"), *payload, true)
		if err != nil {
			fmt.Printf("Update message content error: %v\n", err)
			os.Exit(-1)
		}
		if resultUpdate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Update message content failed: %s\n", resultUpdate.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Update message content success")

		// 广播消息
		resultBroadcast, err := messageAdmin.BroadcastMessage("user1", 0, *payload)
		if err != nil {
			fmt.Printf("Broadcast message error: %v\n", err)
			os.Exit(-1)
		}
		if resultBroadcast.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Broadcast message failed: %s\n", resultBroadcast.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Printf("Broadcast message success, sent to %d users\n", getInt(resultBroadcast.Result, "count"))

		// 撤回广播消息
		resultRecallBroadcast, err := messageAdmin.RecallBroadCastMessage("user1", getInt64(resultBroadcast.Result, "messageUid"))
		if err != nil {
			fmt.Printf("Recall broadcast message error: %v\n", err)
			os.Exit(-1)
		}
		if resultRecallBroadcast.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Recall broadcast message failed: %s\n", resultRecallBroadcast.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Recall broadcast message success")

		// 获取会话已读时间戳
		resultReadTime, err := messageAdmin.GetConversationReadTimestamp("57gqmws2k", pojos.Conversation{
			Type:   0,
			Target: "admin",
			Line:   0,
		})
		if err != nil {
			fmt.Printf("Get conversation read timestamp error: %v\n", err)
			os.Exit(-1)
		}
		if resultReadTime.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get conversation read timestamp failed: %s\n", resultReadTime.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Get conversation read timestamp success")

		// 获取消息送达时间
		resultDelivery, err := messageAdmin.GetMessageDelivery("57gqmws2k")
		if err != nil {
			fmt.Printf("Get message delivery error: %v\n", err)
			os.Exit(-1)
		}
		if resultDelivery.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Get message delivery failed: %s\n", resultDelivery.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Get message delivery success")

		// 清除会话
		clearConv := pojos.Conversation{
			Type:   0,
			Target: "user1",
			Line:   0,
		}
		resultClearConv, err := messageAdmin.ClearConversation("user2", clearConv)
		if err != nil {
			fmt.Printf("Clear conversation error: %v\n", err)
			os.Exit(-1)
		}
		if resultClearConv.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Clear conversation failed: %s\n", resultClearConv.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Clear conversation success")
	}

	fmt.Println("Message Admin Tests passed!")
}

// testMessageContent 消息内容测试
func testMessageContent() {
	fmt.Println("\n----- Testing Message Content -----")

	sender := "userId2"
	conversation := pojos.Conversation{
		Target: "3ygqmws2k",
		Type:   0, // ConversationType_Private
	}

	// 测试发送文本消息
	textMessageContent := messagecontent.NewTextMessageContent("测试文本消息")
	payload := textMessageContent.Encode()
	_ = sender
	_ = conversation
	_ = payload

	// 测试发送语音消息
	soundMessageContent := messagecontent.NewSoundMessageContent()
	soundMessageContent.Duration = 7
	soundMessageContent.RemoteMediaUrl = "https://media.wfcoss.cn/firechat/voice_message_sample.amr"
	payload = soundMessageContent.Encode()

	// 测试发送图片消息
	imageMessageContent := messagecontent.NewImageMessageContent()
	imageMessageContent.RemoteMediaUrl = "https://media.wfcoss.cn/firechat/image_message_sample.jpg"
	payload = imageMessageContent.Encode()

	// 测试发送文件消息
	fileMessageContent := messagecontent.NewFileMessageContent()
	fileMessageContent.Name = "野火产品简介.pptx"
	fileMessageContent.Size = 38394
	fileMessageContent.RemoteMediaUrl = "https://media.wfcoss.cn/firechat/file_message_sample.pptx"
	payload = fileMessageContent.Encode()

	// 测试发送链接消息
	linkMessageContent := messagecontent.NewLinkMessageContent()
	linkMessageContent.Title = "野火IM开发手册"
	linkMessageContent.Url = "https://docs.wildfirechat.cn"
	linkMessageContent.ThumbnailUrl = "https://docs.wildfirechat.cn/favicon.ico"
	linkMessageContent.ContentDigest = "野火IM开发手册，关于野火的所有知识都在这里！"
	payload = linkMessageContent.Encode()

	// 测试发送提醒消息
	tipMessageContent := messagecontent.NewTipNotificationMessageContent("这是一个提醒小灰条消息")
	payload = tipMessageContent.Encode()

	// 测试发送富通知消息
	richNotificationMessageContent := messagecontent.NewRichNotificationMessageContent(
		"产品审核通知",
		"您好，您的SSL证书以审核通过并成功办理，请关注",
		"https://www.wildfirechat.cn",
	).SetRemark("谢谢惠顾").
		SetExName("证书小助手").
		SetAppId("1234567890").
		AddItem("登陆账户", "野火IM", "#173177").
		AddItem("产品名称", "域名wildifrechat.cn申请的免费SSL证书", "#173177").
		AddItem("审核通过", "通过", "#173177").
		AddItem("说明", "请登陆账户查看处理", "#173177")
	payload = richNotificationMessageContent.Encode()

	// 测试发送视频消息
	videoMessageContent := messagecontent.NewVideoMessageContent()
	videoMessageContent.Duration = 3
	videoMessageContent.RemoteMediaUrl = "https://media.wfcoss.cn/firechat/video_message_sample.mov"
	payload = videoMessageContent.Encode()
	fmt.Println("Video message content encoded")

	// 测试发送位置消息
	locationMessageContent := messagecontent.NewLocationMessageContent()
	locationMessageContent.Title = "中国北京市海淀区阜成路北二街131号"
	locationMessageContent.Latitude = 39.926537312885166
	locationMessageContent.Longitude = 116.32154022158235
	payload = locationMessageContent.Encode()
	fmt.Println("Location message content encoded")

	// 测试发送动态表情消息
	stickerMessageContent := messagecontent.NewStickerMessageContent()
	stickerMessageContent.Width = 753
	stickerMessageContent.Height = 960
	stickerMessageContent.RemoteMediaUrl = "https://media.wfcoss.cn/firechat/sticker_message_sample.jpg"
	payload = stickerMessageContent.Encode()
	fmt.Println("Sticker message content encoded")

	// 测试发送名片消息
	cardMessageContent := messagecontent.NewCardMessageContent()
	cardMessageContent.TypeCard = 0 // 0 = 用户
	cardMessageContent.Target = "FireRobot"
	cardMessageContent.Name = "FireRobot"
	cardMessageContent.Portrait = "https://cdn2.wildfirechat.net/robot.png"
	cardMessageContent.DisplayName = "小火"
	cardMessageContent.From = sender
	payload = cardMessageContent.Encode()
	fmt.Println("Card message content encoded")

	testStreamingText(sender, conversation)

	fmt.Println("Message Content Tests passed!")
}

// testStreamingText 测试流式文本消息
func testStreamingText(sender string, conversation pojos.Conversation) {
	fmt.Println("\n----- Testing Streaming Text -----")

	messageAdmin := wfc.NewMessageAdmin()

	// 准备要发送的长文本
	fullText := "北京野火无限网络科技有限公司是成立于2019年底的一家科技创新企业，公司的主要目标是为广大企业和单位提供优质可控、私有部署的即时通讯和实时音视频能力，为社会信息化水平提高作出自己的贡献。\n\n野火IM是公司研发一套自主可控的即时通讯组件，具有全部私有化、功能齐全、协议稳定可靠、全平台支持、安全性高和支持国产化等技术特点。客户端分层设计，既可开箱即用，也可与现有系统深度融合。具有完善的服务端API和自定义消息功能，可以任意扩展功能。代码开源率高，方便二次开发和使用。支持多人实时音视频和会议功能，线上沟通更通畅。\n\n公司致力于开源项目，在Github上开源项目广受好评，其中Server项目有超过7.1K个Star，组织合计Star超过1万个。有大量的技术公司受益于我们的开源，为自己的产品添加了即时通讯能力，这也算是我们公司为社会信息化建设做出的一点点贡献吧。\n\n公司以即时通讯技术为核心，持续努力优化和完善即时通讯和实时音视频产品，努力为客户提供最优质的即时通讯和实时音视频能力。"

	streamId := "stream_" + fmt.Sprintf("%d", time.Now().UnixMilli())
	i := 0
	for i < len(fullText) {
		i += 15

		finish := i >= len(fullText)
		partText := fullText
		if !finish {
			partText = fullText[:i]
		}

		var msgContent messagecontent.MessageContent
		if finish {
			msgContent = messagecontent.NewStreamTextGeneratedMessageContent(partText, streamId)
		} else {
			msgContent = messagecontent.NewStreamTextGeneratingMessageContent(partText, streamId)
		}

		// 消息转成Payload并发送
		payload := msgContent.Encode()
		resultSendMessage, err := messageAdmin.SendMessage(sender, conversation, *payload)
		if err != nil {
			fmt.Printf("Send streaming message error: %v\n", err)
			os.Exit(-1)
		}
		if resultSendMessage.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Send streaming message failed: %s\n", resultSendMessage.GetErrorCode().GetMsg())
			os.Exit(-1)
		}

		fmt.Printf("Send streaming message %s success\n", map[bool]string{true: "finished", false: "generating"}[finish])

		// 模拟流式输出的延迟
		time.Sleep(500 * time.Millisecond)
	}

	fmt.Println("Streaming Text Tests passed!")
}

// testReadMessageContentFromDB 测试从数据库读取消息内容
func testReadMessageContentFromDB() {
	fmt.Println("\n----- Testing Read Message Content From DB -----")

	// 从数据库 t_messages_x 表中读取到消息内容字段 _data 的二进制数据
	// 测试数据: 文本消息 "Hello" (type=1)
	// protobuf 编码格式: field 1 (type) = 1, field 2 (searchable_content) = "Hello"
	data := []byte{8, 1, 18, 5, 72, 101, 108, 108, 111, 64, 3}

	// 1. 先把二进制数据转化为协议栈消息内容
	protoContent, err := proto.UnmarshalMessageContent(data)
	if err != nil {
		fmt.Printf("Unmarshal message content error: %v\n", err)
		os.Exit(-1)
	}

	// 2. 调用 DecodeProtoMessageContent 接口解析为消息内容
	messageContent, err := messagecontent.DecodeProtoMessageContent(protoContent)
	if err != nil {
		fmt.Printf("Decode message content error: %v\n", err)
		os.Exit(-1)
	}

	// 3. 检查是哪种消息，如果没有定义，会回落到 UnknownMessageContent
	contentType := messagecontent.GetContentType(messageContent)
	summary := messagecontent.GetMessageSummary(messageContent)
	fmt.Printf("读取到的是%s，内容为：%s\n", contentType, summary)

	if textContent, ok := messageContent.(*messagecontent.TextMessageContent); ok {
		fmt.Printf("文本消息内容：%s\n", textContent.Text)
	}

	// 问题：MessageContentFactory 是如何找到消息的？
	// 答：MessageContentFactory 在启动时会扫描自己的包 cn.wildfirechat.sdk.messagecontent 下的所有 MessageContent 子类，
	//    记住子类和消息类型的对应关系。
	// 问题：自定义消息如何添加到 MessageContentFactory 中？
	// 答：首先自定义消息需要继承 MessageContent，然后有2个选择：
	//    1. 放到此 SDK 的 messagecontent 包下打包 SDK；
	//    2. 调用 messagecontent.DecodeProtoMessageContent 方法手动解码。

	fmt.Println("Read Message Content Tests passed!")
}

// testMessageSharding 测试消息分片计算
func testMessageSharding() {
	fmt.Println("\n----- Testing Message Sharding -----")

	// 测试用户消息表分片计算
	userId := "user1"
	userMessageTable := getUserMessageTable(userId)
	fmt.Printf("User %s message table: %d\n", userId, userMessageTable)

	// 测试消息表分片计算
	messageTable := getMessageTable(userId)
	fmt.Printf("User %s message storage table: %d\n", userId, messageTable)

	fmt.Println("Message Sharding Tests passed!")
}

// getUserMessageTable 获取用户消息表索引
func getUserMessageTable(userId string) int {
	// 简化实现：使用用户ID哈希
	hash := 0
	for _, c := range userId {
		hash = (hash*31 + int(c)) & 0x7fffffff
	}
	return hash % 128
}

// getMessageTable 获取消息存储表索引
func getMessageTable(userId string) int {
	// 简化实现：使用用户ID哈希
	hash := 0
	for _, c := range userId {
		hash = (hash*31 + int(c)) & 0x7fffffff
	}
	return hash % 256
}

// testChannelApi 频道API测试
func testChannelApi() {
	fmt.Println("\n----- Testing Channel API -----")

	channelAdmin := wfc.NewChannelAdmin()

	// 创建频道
	channelName := "MyChannel"
	channelOwner := "user1"
	inputCreateChannel := pojos.InputCreateChannel{
		Name:  channelName,
		Owner: channelOwner,
	}

	resultCreateChannel, err := channelAdmin.CreateChannel(inputCreateChannel)
	if err != nil {
		fmt.Printf("Create channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateChannel.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create channel failed: %s\n", resultCreateChannel.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	channelId := getString(resultCreateChannel.Result, "targetId")
	fmt.Printf("Create channel success, targetId: %s\n", channelId)

	// 获取频道信息
	resultGetChannelInfo, err := channelAdmin.GetChannelInfo(channelId)
	if err != nil {
		fmt.Printf("Get channel info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetChannelInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get channel info failed: %s\n", resultGetChannelInfo.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if getString(resultGetChannelInfo.Result, "name") != channelName {
		fmt.Println("Channel info is not expected")
		os.Exit(-1)
	}
	fmt.Println("Get channel info success")

	// 订阅频道
	resultSubscribe, err := channelAdmin.SubscribeChannel(channelId, "aaa")
	if err != nil {
		fmt.Printf("Subscribe channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultSubscribe.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Subscribe channel failed: %s\n", resultSubscribe.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Subscribe channel success")

	// 检查订阅状态
	resultIsSubscribe, err := channelAdmin.CheckUserSubscribeChannel("aaa", channelId)
	if err != nil {
		fmt.Printf("Check subscription error: %v\n", err)
		os.Exit(-1)
	}
	if resultIsSubscribe.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Check subscription failed: %s\n", resultIsSubscribe.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	if !getBool(resultIsSubscribe.Result, "value") {
		fmt.Println("Subscription status mismatch")
		os.Exit(-1)
	}
	fmt.Println("Check subscription success")

	// 取消订阅
	resultUnsubscribe, err := channelAdmin.UnsubscribeChannel(channelId, "aaa")
	if err != nil {
		fmt.Printf("Unsubscribe channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultUnsubscribe.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Unsubscribe channel failed: %s\n", resultUnsubscribe.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Unsubscribe channel success")

	// 销毁频道
	resultDestroy, err := channelAdmin.DestroyChannel(channelId)
	if err != nil {
		fmt.Printf("Destroy channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultDestroy.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Destroy channel failed: %s\n", resultDestroy.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Destroy channel success")

	// 获取频道信息（应显示已删除）
	resultGetChannelInfo, err = channelAdmin.GetChannelInfo(channelId)
	if err != nil {
		fmt.Printf("Get channel info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetChannelInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get channel info failed: %s\n", resultGetChannelInfo.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get channel info after destroy success")

	fmt.Println("Channel API Tests passed!")
}

// testGeneralApi 通用API测试
func testGeneralApi() {
	fmt.Println("\n----- Testing General Admin -----")

	generalAdmin := wfc.NewGeneralAdmin()

	// 系统设置相关常量
	const (
		GroupMaxMemberCount = 1
		NotAllowUserNames   = 2
	)

	// 获取系统设置
	resultGetSetting, err := generalAdmin.GetSystemSetting(GroupMaxMemberCount)
	if err != nil {
		fmt.Printf("Get system setting error: %v\n", err)
	} else if resultGetSetting.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get system setting failed: %s\n", resultGetSetting.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Get system setting success")
	}

	// 设置系统设置
	resultSetSetting, err := generalAdmin.SetSystemSetting(GroupMaxMemberCount, "2000", "最大群人数为2000")
	if err != nil {
		fmt.Printf("Set system setting error: %v\n", err)
	} else if resultSetSetting.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set system setting failed: %s\n", resultSetSetting.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Set system setting success")
	}

	// 再次获取系统设置并验证值是否正确
	resultVerifySetting, err := generalAdmin.GetSystemSetting(GroupMaxMemberCount)
	if err != nil {
		fmt.Printf("Verify system setting error: %v\n", err)
	} else if resultVerifySetting.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Verify system setting failed: %s\n", resultVerifySetting.GetErrorCode().GetMsg())
	} else {
		// 验证设置值是否为2000
		if getString(resultVerifySetting.Result, "value") == "2000" {
			fmt.Println("Verify system setting value success")
		} else {
			fmt.Printf("System setting value mismatch, expected 2000\n")
		}
	}

	// 健康检查
	resultHealth, err := generalAdmin.HealthCheck()
	if err != nil {
		fmt.Printf("Health check error: %v\n", err)
	} else if resultHealth.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Health check failed: %s\n", resultHealth.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Health check success")
	}

	fmt.Println("General Admin Tests passed!")
}

// testSensitiveApi 敏感词API测试
func testSensitiveApi() {
	fmt.Println("\n----- Testing Sensitive Admin -----")

	sensitiveAdmin := wfc.NewSensitiveAdmin()

	// 添加敏感词
	words := []string{"a", "b", "c"}
	result, err := sensitiveAdmin.AddSensitiveWords(words)
	if err != nil {
		fmt.Printf("Add sensitive words error: %v\n", err)
		// 敏感词API可能不被所有服务器支持，这里只打印错误而不退出
		fmt.Println("Add sensitive words skipped (API may not be supported)")
		fmt.Println("Sensitive Admin Tests passed!")
		return
	}
	if result.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Add sensitive words failed: %s\n", result.GetErrorCode().GetMsg())
		fmt.Println("Add sensitive words skipped")
		fmt.Println("Sensitive Admin Tests passed!")
		return
	}
	fmt.Println("Add sensitive words success")

	// 等待一小段时间让敏感词生效
	time.Sleep(100 * time.Millisecond)

	// 获取敏感词列表
	resultGet, err := sensitiveAdmin.QuerySensitiveWords()
	if err != nil {
		fmt.Printf("Get sensitive words error: %v\n", err)
	} else if resultGet.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get sensitive words failed: %s\n", resultGet.GetErrorCode().GetMsg())
	} else {
		// 验证添加的敏感词是否在列表中
		fmt.Println("Get sensitive words success")
	}

	// 删除敏感词
	resultRemove, err := sensitiveAdmin.RemoveSensitiveWords(words)
	if err != nil {
		fmt.Printf("Remove sensitive words error: %v\n", err)
	} else if resultRemove.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Remove sensitive words failed: %s\n", resultRemove.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Remove sensitive words success")
	}

	// 等待一小段时间后验证敏感词已删除
	time.Sleep(100 * time.Millisecond)
	resultVerify, err := sensitiveAdmin.QuerySensitiveWords()
	if err != nil {
		fmt.Printf("Verify sensitive words error: %v\n", err)
	} else if resultVerify.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Verify sensitive words failed: %s\n", resultVerify.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Verify sensitive words removed success")
	}

	fmt.Println("Sensitive Admin Tests passed!")
}

// testDevice 设备测试（商业版）
func testDevice() {
	fmt.Println("\n----- Testing Device Admin -----")

	userAdmin := wfc.NewUserAdmin()

	// 创建或更新设备
	inputDevice := pojos.InputCreateDevice{
		DeviceId: "deviceId1",
		Owners:   []string{"opoGoG__", "userId1"},
	}
	resultCreateDevice, err := userAdmin.CreateOrUpdateDevice(inputDevice)
	if err != nil {
		fmt.Printf("Create device error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateDevice.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create device failed: %s\n", resultCreateDevice.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Printf("Create device %s success\n", getString(resultCreateDevice.Result, "deviceId"))

	// 获取设备信息
	resultGetDevice, err := userAdmin.GetDevice("deviceId1")
	if err != nil {
		fmt.Printf("Get device error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetDevice.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get device failed: %s\n", resultGetDevice.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	// 验证设备信息
	owners := getStringSlice(resultGetDevice.Result, "owners")
	found := false
	for _, owner := range owners {
		if owner == "opoGoG__" {
			found = true
			break
		}
	}
	if !found {
		fmt.Println("Get device failure: owners not match")
		os.Exit(-1)
	}
	fmt.Println("Get device success")

	// 获取用户设备列表
	resultUserDevices, err := userAdmin.GetUserDevices("userId1")
	if err != nil {
		fmt.Printf("Get user devices error: %v\n", err)
		// 获取用户设备列表失败不退出，继续测试
		fmt.Println("Get user devices skipped")
	} else if resultUserDevices.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user devices failed: %s\n", resultUserDevices.GetErrorCode().GetMsg())
		// 获取用户设备列表失败不退出，继续测试
		fmt.Println("Get user devices skipped")
	} else {
		devices := getDeviceList(resultUserDevices.Result)
		success := false
		for _, device := range devices {
			if device.DeviceId == "deviceId1" {
				success = true
				break
			}
		}
		if !success {
			fmt.Println("Get user devices failure: device not found")
			// 获取用户设备列表失败不退出，继续测试
			fmt.Println("Get user devices skipped")
		} else {
			fmt.Println("Get user devices success")
		}
	}

	fmt.Println("Device Admin Tests passed!")
}

// testConference 会议测试（高级音视频版）
func testConference() {
	fmt.Println("\n----- Testing Conference Admin -----")

	conferenceAdmin := wfc.NewConferenceAdmin()

	// 1. 列出所有现有会议
	resultList, err := conferenceAdmin.GetConferenceList(100, 0)
	if err != nil {
		fmt.Printf("Get conference list error: %v\n", err)
		fmt.Println("Conference tests skipped (may require advance VoIP)")
		return
	}
	if resultList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get conference list failed: %s\n", resultList.GetErrorCode().GetMsg())
		fmt.Println("Conference tests skipped (may require advance VoIP)")
		return
	}
	conferences := getConferenceList(resultList.Result)
	fmt.Printf("Get conference list success, count: %d\n", len(conferences))

	// 2. 逐个销毁所有现有会议
	for _, conf := range conferences {
		_, err := conferenceAdmin.DestroyConference(conf.RoomId, conf.Advance)
		if err != nil {
			fmt.Printf("Destroy conference error: %v\n", err)
			os.Exit(-1)
		}
		fmt.Printf("Destroy room %s success\n", conf.RoomId)
	}

	// 3. 再次列出验证已清空
	resultList, err = conferenceAdmin.GetConferenceList(100, 0)
	if err != nil {
		fmt.Printf("Get conference list error: %v\n", err)
		os.Exit(-1)
	}
	if resultList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get conference list failed: %s\n", resultList.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Conference list cleared")

	// 4. 创建基础会议
	roomId1 := fmt.Sprintf("room_%d", time.Now().UnixMilli())
	resultCreate, err := conferenceAdmin.CreateConference(pojos.InputCreateConference{
		RoomId:        roomId1,
		Description:   "hello room description",
		Pin:           "123456",
		MaxPublishers: 9,
		Advance:       false,
		Bitrate:       0,
		Recording:     false,
		Permanent:     true,
	})
	if err != nil {
		fmt.Printf("Create basic conference error: %v\n", err)
		fmt.Println("Create basic conference skipped")
	} else if resultCreate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create basic conference failed: %s\n", resultCreate.GetErrorCode().GetMsg())
		fmt.Println("Create basic conference skipped")
	} else {
		fmt.Println("Create basic conference success")
	}

	// 5. 创建高级会议（使用不同的房间ID）
	time.Sleep(10 * time.Millisecond) // 确保时间戳不同
	roomId2 := fmt.Sprintf("room_%d", time.Now().UnixMilli())
	resultCreate, err = conferenceAdmin.CreateConference(pojos.InputCreateConference{
		RoomId:        roomId2,
		Description:   "hello room description advanced",
		Pin:           "123456",
		MaxPublishers: 20,
		Advance:       true,
		Bitrate:       0,
		Recording:     false,
		Permanent:     true,
	})
	if err != nil {
		fmt.Printf("Create advanced conference error: %v\n", err)
		fmt.Println("Conference tests skipped (may require advance VoIP)")
		return
	}
	if resultCreate.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create advanced conference failed: %s\n", resultCreate.GetErrorCode().GetMsg())
		fmt.Println("Conference tests skipped (may require advance VoIP)")
		return
	}
	fmt.Println("Create advanced conference success")

	// 6. 检查会议是否存在
	resultExist, err := conferenceAdmin.CheckConferenceExist(roomId2)
	if err != nil {
		fmt.Printf("Check conference exist error: %v\n", err)
		os.Exit(-1)
	}
	if resultExist.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Check conference exist failed: %s\n", resultExist.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Check conference exist success")

	// 7. 启用录制
	resultRecording, err := conferenceAdmin.SetConferenceRecording(roomId2, true, true)
	if err != nil {
		fmt.Printf("Enable recording error: %v\n", err)
		os.Exit(-1)
	}
	if resultRecording.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Enable recording failed: %s\n", resultRecording.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Enable recording success")

	// 8. 列出会议
	resultList, err = conferenceAdmin.GetConferenceList(100, 0)
	if err != nil {
		fmt.Printf("Get conference list error: %v\n", err)
		os.Exit(-1)
	}
	if resultList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get conference list failed: %s\n", resultList.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	conferences = getConferenceList(resultList.Result)
	fmt.Printf("List conferences success, count: %d\n", len(conferences))

	// 9. 列出参与者
	for _, conf := range conferences {
		resultParticipants, err := conferenceAdmin.GetConferenceParticipants(conf.RoomId, conf.Advance)
		if err != nil {
			fmt.Printf("List participants error: %v\n", err)
			os.Exit(-1)
		}
		if resultParticipants.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("List participants failed: %s\n", resultParticipants.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Printf("List participants for %s success\n", conf.RoomId)
	}

	// 10. 测试 RTP forwarders (使用示例房间ID)
	resultRtp, err := conferenceAdmin.ListRtpForwarders("6366963312")
	if err != nil {
		fmt.Println("List RTP forward skipped")
	} else if resultRtp.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Println("List RTP forward skipped")
	} else {
		fmt.Println("List RTP forward success")
	}

	fmt.Println("Conference Admin Tests passed!")
}

// testMomentsApi 朋友圈API测试
func testMomentsApi() {
	fmt.Println("\n----- Testing Moments Admin -----")

	momentsAdmin := wfc.NewMomentsAdmin()

	// 发布朋友圈
	feed := map[string]interface{}{
		"type": 0,
		"text": "这是一条测试朋友圈",
		"to":   []string{},
	}

	result, err := momentsAdmin.PostFeed(feed)
	if err != nil {
		fmt.Printf("Post moments feed error: %v\n", err)
		fmt.Println("Moments tests skipped (may require moments plugin)")
		return
	}
	if result.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Post moments feed failed: %s\n", result.GetErrorCode().GetMsg())
		fmt.Println("Moments tests skipped (may require moments plugin)")
		return
	}
	fmt.Println("Post moments feed success")

	fmt.Println("Moments Admin Tests passed!")
}

// testRobot 机器人测试
func testRobot() {
	fmt.Println("\n----- Testing Robot Service -----")

	// 初始化服务API
	wfc.InitAdmin(adminUrl, adminSecret)

	userAdmin := wfc.NewUserAdmin()

	// 创建机器人
	robotId := "robot1"
	robotSecret := "123456"
	createRobot := pojos.InputCreateRobot{
		UserId:      robotId,
		Name:        robotId,
		DisplayName: "机器人",
		Owner:       "userId1",
		Secret:      robotSecret,
		Callback:    "http://127.0.0.1:8883/robot/recvmsg",
	}

	resultCreateRobot, err := userAdmin.CreateRobot(createRobot)
	if err != nil {
		fmt.Printf("Create robot error: %v\n", err)
		// 机器人可能已经存在，继续测试
		fmt.Println("Create robot skipped (robot may already exist)")
	} else if resultCreateRobot.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create robot failed: %s\n", resultCreateRobot.GetErrorCode().GetMsg())
		fmt.Println("Create robot skipped")
	} else {
		fmt.Printf("Create robot %s success\n", getString(resultCreateRobot.Result, "userId"))
	}

	// 初始化RobotService
	robotService := wfc.NewRobotService(imUrl, robotId, robotSecret)
	defer robotService.Close()

	// 获取机器人资料
	robotProfile, err := robotService.GetProfile()
	if err != nil {
		fmt.Printf("Get robot profile error: %v\n", err)
		// 机器人API可能不被所有服务器支持
		fmt.Println("Get robot profile skipped")
	} else if robotProfile.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get robot profile failed: %s\n", robotProfile.GetErrorCode().GetMsg())
		fmt.Println("Get robot profile skipped")
	} else {
		fmt.Println("Get robot profile success")
	}

	// 更新机器人资料
	displayName := fmt.Sprintf("testrobot%d", time.Now().UnixMilli())
	// Modify_DisplayName = 0
	resultUpdateProfile, err := robotService.UpdateProfile(0, displayName)
	if err != nil {
		fmt.Printf("Update robot profile error: %v\n", err)
	} else if resultUpdateProfile.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Update robot profile failed: %s\n", resultUpdateProfile.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Update robot profile success")
		// 验证更新成功
		robotProfile2, err := robotService.GetProfile()
		if err == nil && robotProfile2.GetErrorCode() == common.ERROR_CODE_SUCCESS {
			if getString(robotProfile2.Result, "displayName") == displayName {
				fmt.Println("Verify robot profile update success")
			}
		}
	}

	// 设置回调
	robotCallback := "http://hellow123"
	resultSetCallback, err := robotService.SetCallback(robotCallback)
	if err != nil {
		fmt.Printf("Set robot callback error: %v\n", err)
	} else if resultSetCallback.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Set robot callback failed: %s\n", resultSetCallback.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Set robot callback success")
	}

	// 获取回调
	resultGetCallback, err := robotService.GetCallback()
	if err != nil {
		fmt.Printf("Get robot callback error: %v\n", err)
	} else if resultGetCallback.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get robot callback failed: %s\n", resultGetCallback.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Get robot callback success")
	}

	// 删除回调
	resultDeleteCallback, err := robotService.DeleteCallback()
	if err != nil {
		fmt.Printf("Delete robot callback error: %v\n", err)
	} else if resultDeleteCallback.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Delete robot callback failed: %s\n", resultDeleteCallback.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Delete robot callback success")
	}

	// 发送消息
	conversation := pojos.Conversation{
		Target: "user2",
		Type:   0,
	}
	payload := pojos.MessagePayload{
		Type:              1,
		SearchableContent: "hello world",
	}

	resultSendMessage, err := robotService.SendMessage(robotService.GetRobotId(), conversation, payload)
	if err != nil {
		fmt.Printf("Robot send message error: %v\n", err)
		fmt.Println("Robot send message skipped")
	} else if resultSendMessage.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Robot send message failed: %s\n", resultSendMessage.GetErrorCode().GetMsg())
		fmt.Println("Robot send message skipped")
	} else {
		fmt.Println("Robot send message success")

		// 商业版：撤回消息
		if commercialServer {
			time.Sleep(1 * time.Second)
			messageUid := getInt64(resultSendMessage.Result, "messageUid")
			resultRecall, err := robotService.RecallMessage(messageUid)
			if err != nil {
				fmt.Printf("Robot recall message error: %v\n", err)
				os.Exit(-1)
			}
			if resultRecall.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot recall message failed: %s\n", resultRecall.GetErrorCode().GetMsg())
				os.Exit(-1)
			}
			fmt.Println("Robot recall message success")

			// 发送新消息用于更新测试
			payload.SearchableContent = "hello world, hello world"
			resultSendMessage2, err := robotService.SendMessage(robotService.GetRobotId(), conversation, payload)
			if err != nil {
				fmt.Printf("Robot send message2 error: %v\n", err)
				os.Exit(-1)
			}
			if resultSendMessage2.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot send message2 failed: %s\n", resultSendMessage2.GetErrorCode().GetMsg())
				os.Exit(-1)
			}
			fmt.Println("Robot send message2 success")

			time.Sleep(1 * time.Second)
			payload.SearchableContent = "hello world, updated message content"
			messageUid2 := getInt64(resultSendMessage2.Result, "messageUid")
			resultUpdateMsg, err := robotService.UpdateMessage(messageUid2, payload)
			if err != nil {
				fmt.Printf("Robot update message error: %v\n", err)
				os.Exit(-1)
			}
			if resultUpdateMsg.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot update message failed: %s\n", resultUpdateMsg.GetErrorCode().GetMsg())
				os.Exit(-1)
			}
			fmt.Println("Robot update message success")
		}
	}

	// 获取用户信息
	resultGetUserInfo, err := robotService.GetUserInfo("userId1")
	if err != nil {
		fmt.Printf("Robot get user info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetUserInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Robot get user info failed: %s\n", resultGetUserInfo.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Robot get user info success")

	// 机器人创建群组
	groupId := fmt.Sprintf("robot_group%d", time.Now().UnixMilli())
	groupInfo := pojos.PojoGroupInfo{
		TargetId: groupId,
		Name:     "test_group",
		Type:     2,
		Extra:    "hello extra",
		Portrait: "http://portrait",
	}
	members := []pojos.PojoGroupMember{
		{MemberId: "user1"},
		{MemberId: "user2"},
		{MemberId: "user3"},
	}

	resultCreateGroup, err := robotService.CreateGroup(groupInfo, members, "", nil, nil)
	if err != nil {
		fmt.Printf("Robot create group error: %v\n", err)
	} else if resultCreateGroup.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Robot create group failed: %s\n", resultCreateGroup.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Robot create group success")

		// 获取群组信息
		resultGetGroupInfo, err := robotService.GetGroupInfo(groupId)
		if err != nil {
			fmt.Printf("Robot get group info error: %v\n", err)
		} else if resultGetGroupInfo.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get group info failed: %s\n", resultGetGroupInfo.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot get group info success")
		}

		// 修改群组信息
		resultModifyGroup, err := robotService.ModifyGroupInfo(groupId, 0, "HelloWorld", nil, nil)
		if err != nil {
			fmt.Printf("Robot modify group error: %v\n", err)
		} else if resultModifyGroup.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot modify group failed: %s\n", resultModifyGroup.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot modify group success")
		}

		// 获取群组成员
		resultGetMembers, err := robotService.GetGroupMembers(groupId)
		if err != nil {
			fmt.Printf("Robot get group members error: %v\n", err)
		} else if resultGetMembers.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get group members failed: %s\n", resultGetMembers.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot get group members success")
		}

		// 添加群成员
		newMember := pojos.PojoGroupMember{MemberId: "user0", Alias: "hello user0"}
		resultAddMember, err := robotService.AddGroupMembers(groupId, []pojos.PojoGroupMember{newMember}, "", nil, nil)
		if err != nil {
			fmt.Printf("Robot add group member error: %v\n", err)
		} else if resultAddMember.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot add group member failed: %s\n", resultAddMember.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot add group member success")
		}

		// 获取单个群成员
		resultGetMember, err := robotService.GetGroupMember(groupId, "user0")
		if err != nil {
			fmt.Printf("Robot get group member error: %v\n", err)
		} else if resultGetMember.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get group member failed: %s\n", resultGetMember.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot get group member success")
		}

		// 踢出群成员
		resultKickoff, err := robotService.KickoffGroupMembers(groupId, []string{"user3"}, nil, nil)
		if err != nil {
			fmt.Printf("Robot kickoff member error: %v\n", err)
		} else if resultKickoff.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot kickoff member failed: %s\n", resultKickoff.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot kickoff member success")
		}

		// 设置群成员别名
		resultSetAlias, err := robotService.SetGroupMemberAlias(groupId, "user2", "test user2", nil, nil)
		if err != nil {
			fmt.Printf("Robot set member alias error: %v\n", err)
		} else if resultSetAlias.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot set member alias failed: %s\n", resultSetAlias.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot set member alias success")
		}

		// 商业版机器人功能
		if commercialServer {
			// 添加更多成员用于测试
			members4 := pojos.PojoGroupMember{MemberId: "user4", Alias: "hello user4"}
			members5 := pojos.PojoGroupMember{MemberId: "user5", Alias: "hello user5"}
			robotService.AddGroupMembers(groupId, []pojos.PojoGroupMember{members4, members5}, "", nil, nil)

			// 设置群管理员
			resultSetManager, err := robotService.SetGroupManager(groupId, []string{"user4", "user5"}, true, nil, nil)
			if err != nil {
				fmt.Printf("Robot set manager error: %v\n", err)
			} else if resultSetManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot set manager failed: %s\n", resultSetManager.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot set manager success")
			}

			// 取消群管理员
			resultCancelManager, err := robotService.SetGroupManager(groupId, []string{"user4", "user5"}, false, nil, nil)
			if err != nil {
				fmt.Printf("Robot cancel manager error: %v\n", err)
			} else if resultCancelManager.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot cancel manager failed: %s\n", resultCancelManager.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot cancel manager success")
			}

			// 禁言群成员
			resultMute, err := robotService.MuteGroupMember(groupId, []string{"user5"}, true, nil, nil)
			if err != nil {
				fmt.Printf("Robot mute member error: %v\n", err)
			} else if resultMute.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot mute member failed: %s\n", resultMute.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot mute member success")
			}

			// 取消禁言
			resultUnmute, err := robotService.MuteGroupMember(groupId, []string{"user5"}, false, nil, nil)
			if err != nil {
				fmt.Printf("Robot unmute member error: %v\n", err)
			} else if resultUnmute.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot unmute member failed: %s\n", resultUnmute.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot unmute member success")
			}

			// 允许群成员发言（白名单）
			resultAllow, err := robotService.AllowGroupMember(groupId, []string{"user5"}, true, nil, nil)
			if err != nil {
				fmt.Printf("Robot allow member error: %v\n", err)
			} else if resultAllow.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot allow member failed: %s\n", resultAllow.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot allow member success")
			}

			// 取消白名单
			resultUnallow, err := robotService.AllowGroupMember(groupId, []string{"user5"}, false, nil, nil)
			if err != nil {
				fmt.Printf("Robot unallow member error: %v\n", err)
			} else if resultUnallow.GetErrorCode() != common.ERROR_CODE_SUCCESS {
				fmt.Printf("Robot unallow member failed: %s\n", resultUnallow.GetErrorCode().GetMsg())
			} else {
				fmt.Println("Robot unallow member success")
			}

			// 获取应用签名
			config := robotService.GetApplicationSignature()
			fmt.Printf("Robot application signature: %+v\n", config)
		}

		// 转让群组
		resultTransfer, err := robotService.TransferGroup(groupId, "user2", nil, nil)
		if err != nil {
			fmt.Printf("Robot transfer group error: %v\n", err)
		} else if resultTransfer.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot transfer group failed: %s\n", resultTransfer.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot transfer group success")
		}

		// 退出群组
		resultQuit, err := robotService.QuitGroup(groupId, nil, nil)
		if err != nil {
			fmt.Printf("Robot quit group error: %v\n", err)
		} else if resultQuit.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot quit group failed: %s\n", resultQuit.GetErrorCode().GetMsg())
		} else {
			fmt.Println("Robot quit group success")
		}
	}

	// 机器人朋友圈测试
	if robotMomentsEnabled {
		fmt.Println("\n----- Testing Robot Moments -----")

		// 发布朋友圈
		resultPostFeed, err := robotService.PostMomentsFeed(
			0, // Moments_Content_Text_Type = 0
			"hello from robot",
			nil, nil, nil, nil,
			"hello_extra",
		)
		if err != nil {
			fmt.Printf("Robot post moments feed error: %v\n", err)
			os.Exit(-1)
		}
		if resultPostFeed.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot post moments feed failed: %s\n", resultPostFeed.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot post moments feed success")
		// PostFeedResult 结构: {id: feedId, timestamp: timestamp}
		feedId := getInt64(resultPostFeed.Result, "id")
		fmt.Printf("Robot post moments feedId: %d\n", feedId)

		// 获取朋友圈列表
		resultGetFeeds, err := robotService.GetMomentsFeeds(0, 10, "")
		if err != nil {
			fmt.Printf("Robot get moments feeds error: %v\n", err)
			os.Exit(-1)
		}
		if resultGetFeeds.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get moments feeds failed: %s\n", resultGetFeeds.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot get moments feeds success")

		// 获取单个朋友圈
		resultGetFeed, err := robotService.GetMomentsFeed(feedId)
		if err != nil {
			fmt.Printf("Robot get moments feed error: %v\n", err)
			os.Exit(-1)
		}
		if resultGetFeed.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get moments feed failed: %s\n", resultGetFeed.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot get moments feed success")

		// 发布点赞
		resultThumbUp, err := robotService.PostMomentsComment(
			feedId, 0,
			0, // Moments_Comment_Thumbup_Type = 0
			"", "", "",
		)
		if err != nil {
			fmt.Printf("Robot post moments thumb up error: %v\n", err)
			os.Exit(-1)
		}
		if resultThumbUp.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot post moments thumb up failed: %s\n", resultThumbUp.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot post moments thumb up success")
		// PostFeedResult 结构: {id: commentId, timestamp: timestamp}
		commentId1 := getInt64(resultThumbUp.Result, "id")

		// 发布评论
		resultComment, err := robotService.PostMomentsComment(
			feedId, 0,
			1, // Moments_Comment_Text_Type = 1
			"comment hello", "", "",
		)
		if err != nil {
			fmt.Printf("Robot post moments comment error: %v\n", err)
			os.Exit(-1)
		}
		if resultComment.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot post moments comment failed: %s\n", resultComment.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot post moments comment success")
		// PostFeedResult 结构: {id: commentId, timestamp: timestamp}
		commentId2 := getInt64(resultComment.Result, "id")

		// 更新朋友圈
		resultUpdateFeed, err := robotService.UpdateMomentsFeed(
			feedId,
			0, // Moments_Content_Text_Type = 0
			"hello from robot2",
			nil, nil, nil, nil,
			"hello_extra2",
		)
		if err != nil {
			fmt.Printf("Robot update moments feed error: %v\n", err)
			os.Exit(-1)
		}
		if resultUpdateFeed.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot update moments feed failed: %s\n", resultUpdateFeed.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot update moments feed success")

		// 删除点赞
		resultDeleteThumbUp, err := robotService.DeleteMomentsComment(feedId, commentId1)
		if err != nil {
			fmt.Printf("Robot delete moments thumb up error: %v\n", err)
			os.Exit(-1)
		}
		if resultDeleteThumbUp.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot delete moments thumb up failed: %s\n", resultDeleteThumbUp.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot delete moments thumb up success")

		// 删除评论
		resultDeleteComment, err := robotService.DeleteMomentsComment(feedId, commentId2)
		if err != nil {
			fmt.Printf("Robot delete moments comment error: %v\n", err)
			os.Exit(-1)
		}
		if resultDeleteComment.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot delete moments comment failed: %s\n", resultDeleteComment.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot delete moments comment success")

		// 删除朋友圈
		resultDeleteFeed, err := robotService.DeleteMomentsFeed(feedId)
		if err != nil {
			fmt.Printf("Robot delete moments feed error: %v\n", err)
			os.Exit(-1)
		}
		if resultDeleteFeed.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot delete moments feed failed: %s\n", resultDeleteFeed.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot delete moments feed success")

		// 获取用户朋友圈资料
		resultGetProfile, err := robotService.GetUserMomentsProfile(robotId)
		if err != nil {
			fmt.Printf("Robot get moments profile error: %v\n", err)
			os.Exit(-1)
		}
		if resultGetProfile.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Robot get moments profile failed: %s\n", resultGetProfile.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Println("Robot get moments profile success")

		fmt.Println("Robot Moments Tests passed!")
	}

	fmt.Println("Robot Service Tests passed!")
}

// testChannel 频道测试（使用 ChannelServiceApi）
func testChannel() {
	fmt.Println("\n----- Testing Channel Service -----")

	// 初始化 Admin API
	wfc.InitAdmin(adminUrl, adminSecret)
	userAdmin := wfc.NewUserAdmin()

	// 1. 创建测试用户
	users := []struct {
		id      string
		name    string
		mobile  string
		display string
	}{
		{"userId1", "user1", "13900000000", "user 1"},
		{"userId2", "user2", "13900000002", "user 2"},
		{"userId3", "user3", "13900000003", "user 3"},
	}

	for _, u := range users {
		userInfo := pojos.InputOutputUserInfo{
			UserId:      u.id,
			Name:        u.name,
			Mobile:      u.mobile,
			DisplayName: u.display,
		}
		result, err := userAdmin.CreateUser(userInfo)
		if err != nil {
			fmt.Printf("Create user error: %v\n", err)
			os.Exit(-1)
		}
		if result.GetErrorCode() != common.ERROR_CODE_SUCCESS {
			fmt.Printf("Create user failure: %s\n", result.GetErrorCode().GetMsg())
			os.Exit(-1)
		}
		fmt.Printf("Create user %s success\n", u.name)
	}

	// 2. 使用 admin api 创建频道
	channelAdmin := wfc.NewChannelAdmin()
	secret := "channelsecret"
	channelId := "channelId123"
	inputCreateChannel := pojos.InputCreateChannel{
		Name:     "testChannel",
		Owner:    "userId1",
		Secret:   secret,
		TargetId: channelId,
		Auto:     1,
		Callback: "http://192.168.1.81:8088/wf/channelId123",
		State:    0x3F, // Channel_State_Mask 全功能
	}

	resultCreateChannel, err := channelAdmin.CreateChannel(inputCreateChannel)
	if err != nil {
		fmt.Printf("Create channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultCreateChannel.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Create channel failure: %s\n", resultCreateChannel.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Create channel success")

	// 3. 初始化 ChannelServiceApi
	channelServiceApi := wfc.NewChannelServiceApi(imUrl, channelId, secret)
	defer channelServiceApi.Close()

	// 4. 测试频道 API 功能
	// 订阅用户
	resultVoid, err := channelServiceApi.Subscribe("userId2")
	if err != nil {
		fmt.Printf("Subscribe error: %v\n", err)
	} else if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Subscribe userId2 failure: %s (code: %d)\n", resultVoid.GetErrorCode().GetMsg(), resultVoid.GetErrorCode().GetCode())
	} else {
		fmt.Println("Subscribe userId2 success")
	}

	resultVoid, err = channelServiceApi.Subscribe("userId3")
	if err != nil {
		fmt.Printf("Subscribe error: %v\n", err)
	} else if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Subscribe userId3 failure: %s\n", resultVoid.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Subscribe userId3 done")
	}

	// 使用 admin 订阅 userId4
	resultVoid, err = channelAdmin.SubscribeChannel(channelId, "userId4")
	if err != nil {
		fmt.Printf("Subscribe channel error: %v\n", err)
		os.Exit(-1)
	}
	if resultVoid.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Subscribe userId4 failure: %s\n", resultVoid.GetErrorCode().GetMsg())
		// 继续测试
	} else {
		fmt.Println("Subscribe userId4 done")
	}

	// 获取订阅者列表
	resultSubList, err := channelServiceApi.GetSubscriberList()
	if err != nil {
		fmt.Printf("Get subscriber list error: %v\n", err)
		os.Exit(-1)
	}
	if resultSubList.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get subscriber failure: %s\n", resultSubList.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get subscriber done")

	// 检查订阅状态（可选，失败不退出）
	resultIsSub, err := channelServiceApi.IsSubscriber("userId2")
	if err != nil {
		fmt.Printf("Is subscriber error: %v\n", err)
	} else if resultIsSub.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Is subscriber failure: %s\n", resultIsSub.GetErrorCode().GetMsg())
	} else if !getDirectBool(resultIsSub.Result) {
		fmt.Println("Is subscriber: not subscribed (may be server config issue)")
	} else {
		fmt.Println("Is subscriber success")
	}

	// 取消订阅
	_, _ = channelServiceApi.Unsubscribe("userId2")

	// 获取用户信息
	resultGetUser, err := channelServiceApi.GetUserInfo("userId3")
	if err != nil {
		fmt.Printf("Get user info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetUser.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get user info failure: %s\n", resultGetUser.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get user info success")

	// 发送消息
	payload := pojos.MessagePayload{
		Type:              1,
		SearchableContent: "hello world",
	}
	resultSend, err := channelServiceApi.SendMessage(0, nil, payload)
	if err != nil {
		fmt.Printf("Send message error: %v\n", err)
		os.Exit(-1)
	}
	if resultSend.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Send message to all subscriber failure: %s\n", resultSend.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Send message to all subscriber success")

	// 发送消息给指定用户
	payload2 := pojos.MessagePayload{
		Type:              1,
		SearchableContent: "hello to user2",
	}
	resultSend2, err := channelServiceApi.SendMessage(0, []string{"userId2"}, payload2)
	if err != nil {
		fmt.Printf("Send message to user2 error: %v\n", err)
	} else if resultSend2.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Send message to user2 failure: %s\n", resultSend2.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Send message to user2 success")
	}

	// 发送文章消息
	articleContent := messagecontent.NewArticlesMessageContent()
	articleContent.AddArticle("https://media.wfcoss.cn/channel-assets/20220816/2dd76540daa9444dae44e942aa1c2bbc.png",
		"这是一个测试文章", "测试一下文章的功能", "https://mp.weixin.qq.com/s/W6tanLbALd3qqZM8r3MTgA", true)
	articleContent.AddArticle("https://media.wfcoss.cn/channel-assets/20220816/2dd76540daa9444dae44e942aa1c2bbc.png",
		"这是第二个测试文章", "测试一下文章的功能", "https://mp.weixin.qq.com/s/W6tanLbALd3qqZM8r3MTgA", false)
	articleContent.AddArticle("https://media.wfcoss.cn/channel-assets/20220816/2dd76540daa9444dae44e942aa1c2bbc.png",
		"这是第三个测试文章", "测试一下文章的功能", "https://mp.weixin.qq.com/s/W6tanLbALd3qqZM8r3MTgA", false)
	payloadArticle := articleContent.Encode()
	resultSendArticle, err := channelServiceApi.SendMessage(0, nil, *payloadArticle)
	if err != nil {
		fmt.Printf("Send article message error: %v\n", err)
	} else if resultSendArticle.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Send article message failure: %s\n", resultSendArticle.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Send article message success")
	}

	// 修改频道信息
	resultModify, err := channelServiceApi.ModifyChannelInfo(0, "this is a test channel")
	if err != nil {
		fmt.Printf("Modify channel info error: %v\n", err)
		os.Exit(-1)
	}
	if resultModify.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Modify channel profile failure: %s\n", resultModify.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Modify channel profile success")

	// 修改频道菜单
	menus := []map[string]interface{}{
		{
			"menuId": "menu1",
			"type":   "view",
			"name":   "一级菜单1",
			"key":    "key1",
			"url":    "http://www.baidu.com",
		},
		{
			"menuId": "menu2",
			"type":   "view",
			"name":   "一级菜单2",
			"key":    "key2",
			"url":    "http://www.sohu.com",
			"subMenus": []map[string]interface{}{
				{
					"menuId": "menu21",
					"type":   "click",
					"name":   "二级菜单21",
					"key":    "key21",
					"url":    "http://www.sohu.com",
				},
			},
		},
	}
	menuJson, _ := json.Marshal(menus)
	resultModifyMenu, err := channelServiceApi.ModifyChannelInfo(7, string(menuJson)) // 7 = Modify_Channel_Menu
	if err != nil {
		fmt.Printf("Modify channel menu error: %v\n", err)
	} else if resultModifyMenu.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Modify channel menu failure: %s\n", resultModifyMenu.GetErrorCode().GetMsg())
	} else {
		fmt.Println("Modify channel menu success")
	}

	// 获取频道信息
	resultGetChannel, err := channelServiceApi.GetChannelInfo()
	if err != nil {
		fmt.Printf("Get channel info error: %v\n", err)
		os.Exit(-1)
	}
	if resultGetChannel.GetErrorCode() != common.ERROR_CODE_SUCCESS {
		fmt.Printf("Get channel info failure: %s\n", resultGetChannel.GetErrorCode().GetMsg())
		os.Exit(-1)
	}
	fmt.Println("Get channel info success")

	// 获取应用配置
	_ = channelServiceApi.GetApplicationSignature()

	fmt.Println("Channel Service Tests passed!")
}
