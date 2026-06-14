package main

import (
	"goChat/etcd"
	"goChat/mq"
	"goChat/router"
	"goChat/service/rpc_server"
)

func main() {
	//db.Init()
	mq.InitMessageMQ("amqp://admin:admin@localhost:5672/")
	go etcd.InitETCD()
	go rpc_server.InitRPCServer()
	r := router.Route()
	router.WSRouter()
	r.Run(":8080")
}
