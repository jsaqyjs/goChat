package rpc_server

import (
	"context"
	"fmt"
	"goChat/pkg/protocol/pb"
	"goChat/service/ws"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"log"
	"net"
)

type ConnectServer struct {
	pb.UnsafeConnectServer // 禁止向前兼容
}

func (*ConnectServer) DeliverMessage(ctx context.Context, req *pb.DeliverMessageReq) (*emptypb.Empty, error) {
	resp := &emptypb.Empty{}

	// 获取本地连接
	conn := ws.GetServer().GetConn(uint(req.ReceiverId))
	if conn == nil || conn.GetUserId() != uint(req.ReceiverId) {
		fmt.Println("[DeliverMessage] 连接不存在 user_id:", req.ReceiverId)
		return resp, nil
	}

	// 消息发送
	conn.SendMsg(uint(req.ReceiverId), req.Data)
	return resp, nil
}

func (*ConnectServer) DeliverMessageAll(ctx context.Context, req *pb.DeliverMessageAllReq) (*emptypb.Empty, error) {
	resp := &emptypb.Empty{}

	// 进行本地推送
	ws.GetServer().SendMessageAll(req.GetReceiverId_2Data())

	return resp, nil
}

func InitRPCServer() {
	rpcPort := 9092

	server := grpc.NewServer()
	pb.RegisterConnectServer(server, &ConnectServer{})

	listen, err := net.Listen("tcp", fmt.Sprintf(":%s", rpcPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	fmt.Println("rpc server 启动 ", rpcPort)

	if err := server.Serve(listen); err != nil {
		log.Fatalf("failed to rpc serve: %v", err)
	}
}
