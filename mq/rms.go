package mq

import (
	"fmt"
	"github.com/wagslane/go-rabbitmq"
	"goChat/dao"
	"goChat/pkg/mq"
)

const (
	MessageQueue        = "message.queue"         // 队列名称
	MessageRoutingKey   = "message.routing.key"   // 路由键
	MessageExchangeName = "message.exchange.name" // 交换机名称
)

var (
	MessageMQ *mq.Conn
)

func InitMessageMQ(url string) {
	MessageMQ = mq.InitRabbitMQ(url, MessageCreateHandler, MessageQueue, MessageRoutingKey, MessageExchangeName)
}
func MessageCreateHandler(d rabbitmq.Delivery) rabbitmq.Action {
	messageModels := dao.ProtoMarshalToMessage(d.Body)
	if messageModels == nil {
		fmt.Println("空的")
		return rabbitmq.NackDiscard
	}
	err := dao.CreateMessage(messageModels...)
	if err != nil {
		fmt.Println("[MessageCreateHandler] model.CreateMessage 失败，err:", err)
		return rabbitmq.NackDiscard
	}

	//fmt.Println("处理完消息：", string(d.Body))
	return rabbitmq.Ack
}
