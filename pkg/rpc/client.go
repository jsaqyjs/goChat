package rpc

import (
	"fmt"
	"goChat/pkg/protocol/pb"
	"google.golang.org/grpc"
)

var (
	ConnServerClient pb.ConnectClient
)

// GetServerClient1 获取 grpc 连接
func GetServerClient1(addr string) pb.ConnectClient {
	client, err := grpc.Dial(addr, grpc.WithInsecure())
	if err != nil {
		fmt.Println("grpc client Dial err, err:", err)
		panic(err)
	}
	ConnServerClient = pb.NewConnectClient(client)
	return ConnServerClient
}
