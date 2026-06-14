package ws

import (
	"fmt"
	"goChat/cache"
	"goChat/common"
	"goChat/dao"
	"goChat/pkg/protocol/pb"
	"goChat/pkg/util"
	"google.golang.org/protobuf/proto"
)

type Handler func()

type Req struct {
	conn *Conn   // 连接
	data []byte  // 客户端发送的请求数据
	f    Handler // 该请求需要执行的路由函数
}

func (r *Req) Login() {
	// 检查用户是否已登录 只能防止同一个连接多次调用 Login
	if r.conn.GetUserId() != 0 {
		fmt.Println("[用户登录] 用户已登录")
		return
	}

	// 消息解析 proto string -> struct
	loginMsg := new(pb.LoginMsg)
	err := proto.Unmarshal(r.data, loginMsg)
	if err != nil {
		fmt.Println("[用户登录] unmarshal error,err:", err)
		return
	}
	// 登录校验
	userClaims, err := util.AnalyseToken(string(loginMsg.Token))
	if err != nil {
		fmt.Println("[用户登录] AnalyseToken err:", err)
		return
	}

	// 检查用户是否已经在其他连接登录
	onlineAddr, err := cache.GetUserOnline(userClaims.UserId)
	if onlineAddr != "" {
		// TODO 更友好的提示
		fmt.Println("[用户登录] 用户已经在其他连接登录")
		r.conn.Stop()
		return
	}

	// Redis 存储用户数据 k: userId,  v: grpc地址，方便用户能直接通过这个地址进行 rpc 方法调用
	//grpcServerAddr := fmt.Sprintf("%s:%s", config.GlobalConfig.App.IP, config.GlobalConfig.App.RPCPort)
	//这里填固定值
	grpcServerAddr := "127.0.0.1:9092"
	err = cache.SetUserOnline(userClaims.UserId, grpcServerAddr)
	if err != nil {
		fmt.Println("[用户登录] 系统错误")
		return
	}

	// 设置 user_id
	r.conn.SetUserId(userClaims.UserId)

	// 加入到 connMap 中
	r.conn.server.AddConn(userClaims.UserId, r.conn)

	// 回复ACK,包装ACK
	bytes, err := GetOutputMsg(pb.CmdType_CT_ACK, int32(common.OK), &pb.ACKMsg{Type: pb.ACKType_AT_Login})
	if err != nil {
		fmt.Println("[用户登录] proto.Marshal err:", err)
		return
	}
	// 回复发送 Login 请求的客户端 发送ACK
	r.conn.SendMsg(userClaims.UserId, bytes)
}
func (r *Req) Heartbeat() {
	// TODO 更新当前用户状态，不做回复
}

// MessageHandler 客户端A 发送消息
func (r *Req) MessageHandler() {
	// 1.解析消息（二进制 → UpMsg 结构体）
	// 发送的上行消息
	msg := new(pb.UpMsg)
	// 消息解析 proto string -> struct
	err := proto.Unmarshal(r.data, msg)
	if err != nil {
		fmt.Println("[消息处理] unmarshal error,err:", err)
		return
	}
	// 2.可靠性检查（clientId 是否按预期递增）
	if !r.conn.CompareAndIncrClientID(uint(msg.ClientId)) {
		fmt.Println("不是想要收到的 clientID，不进行处理, msg:", msg)
		return
	}
	// 3. 安全校验（发送者 ID 是否匹配）
	if uint(msg.Msg.SenderId) != r.conn.GetUserId() {
		fmt.Println("[消息处理] 发送者有误")
		return
	}
	// 4. 业务校验（单聊不能发给自己）
	if msg.Msg.SessionType == pb.SessionType_ST_Single && uint(msg.Msg.SenderId) == r.conn.GetUserId() {
		fmt.Println("[消息处理] 接收者有误")
		return
	}
	// 5. 消息落库（给自己存一份，但不推送）
	seq, err := SendToUser(msg.Msg, uint(msg.Msg.SenderId))
	if err != nil {
		fmt.Println("[消息处理] send to 自己出错, err:", err)
		return
	}
	// 6. 消息转发（单聊 → 发给接收者；群聊 → 发给群所有人）
	switch msg.Msg.SessionType {
	case pb.SessionType_ST_Single:
		_, err = SendToUser(msg.Msg, uint(msg.Msg.ReceiverId))
	case pb.SessionType_ST_Group:
		err = SendToGroup(msg.Msg)
	default:
		fmt.Println("[消息处理] 会话类型错误")
		return
	}
	if err != nil {
		fmt.Println("[消息处理] 系统错误")
		return
	}
	// 7. 回复 ACK（告诉客户端A"消息已收到"）
	ackBytes, err := GetOutputMsg(pb.CmdType_CT_ACK, common.OK, &pb.ACKMsg{
		Seq:      uint64(seq),
		Type:     pb.ACKType_AT_Up,
		ClientId: msg.ClientId,
	})
	if err != nil {
		fmt.Println("[消息处理] proto.Marshal err:", err)
		return
	}
	// 回复发送 Message 请求的客户端 A
	r.conn.SendMsg(uint(msg.Msg.SenderId), ackBytes)
}

// Sync  消息同步，拉取离线消息
func (r *Req) Sync() {
	msg := new(pb.SyncInputMsg)
	err := proto.Unmarshal(r.data, msg)
	if err != nil {
		fmt.Println("[离线消息] unmarshal error,err:", err)
		return
	}
	// 根据 seq 查询，得到比 seq 大的用户消息
	messages, hasMore, err := dao.ListByUserIdAndSeq(r.conn.GetUserId(), uint(msg.Seq), dao.MessageLimit)
	if err != nil {
		fmt.Println("[离线消息] model.ListByUserIdAndSeq error, err:", err)
		return
	}
	pbMessage := dao.MessagesToPB(messages)
	ackBytes, err := GetOutputMsg(pb.CmdType_CT_Sync, int32(common.OK), &pb.SyncOutputMsg{
		Messages: pbMessage,
		HasMore:  hasMore,
	})
	if err != nil {
		fmt.Println("[离线消息] proto.Marshal err:", err)
		return
	}
	// 回复
	r.conn.SendMsg(r.conn.GetUserId(), ackBytes)

}
