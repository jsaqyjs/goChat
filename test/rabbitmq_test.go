package test

import (
	"fmt"
	"github.com/streadway/amqp"
	"log"
	"testing"
)

func TestRabbitmq(t *testing.T) {
	// 建立连接
	// 创建通道
	// 建立消费队列
	// 创建交换机
	// 根据队列绑定交换机
	// 生产
	conn, err := amqp.Dial("amqp://admin:admin@localhost:5672/")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()
	q1, err := ch.QueueDeclare(
		"queueName", // 队列名称
		false,       // 持久性
		false,       // 自动删除
		false,       // 排他性
		false,       // 非阻塞
		nil,         // 其他参数
	)

	if err != nil {
		log.Fatal(err)
	}
	q2, err := ch.QueueDeclare(
		"queueName2", // 队列名称
		false,        // 持久性
		false,        // 自动删除
		false,        // 排他性
		false,        // 非阻塞
		nil,          // 其他参数
	)
	if err != nil {
		log.Fatal(err)
	}
	exChangeName := "logs2"
	err = ch.ExchangeDeclare(
		exChangeName,
		"direct", // 交换器类型
		true,     // 持久化
		false,    // 非自动删除
		false,    // 内部使用
		false,    // 不等待服务器确认
		nil,      // 额外参数
	)
	if err != nil {
		log.Fatalf("声明交换器失败 %s", err)
	}
	// 将队列绑定到交换器（关键步骤）
	err = ch.QueueBind(
		q1.Name,      // 队列名称
		"queueName",  // 路由键（fanout 类型忽略）
		exChangeName, // 交换器名称
		false,        // 不等待服务器确认
		nil,          // 额外参数
	)
	err = ch.QueueBind(
		q2.Name,      // 队列名称
		"queueName2", // 路由键（fanout 类型忽略）
		exChangeName, // 交换器名称
		false,        // 不等待服务器确认
		nil,          // 额外参数
	)
	if err != nil {
		log.Fatalf("队列绑定交换器失败 %s", err)
	}
	for i := 0; i < 20; i++ {
		// 发送消息
		body := fmt.Sprintf("msg-%d", i)
		err = ch.Publish(
			exChangeName, //  交换器名称
			"queueName",  //
			false,        // mandatory
			false,        // immediate
			amqp.Publishing{
				Body: []byte(body),
			})
		if err != nil {
			log.Fatal(err)
			return
		}
		fmt.Printf("发送消息: %s\n", body)
	}
	for i := 0; i < 10; i++ {
		// 发送消息
		body := fmt.Sprintf("msg-%d", i)
		err = ch.Publish(
			exChangeName, //  交换器名称
			"queueName2", //
			false,        // mandatory
			false,        // immediate
			amqp.Publishing{
				Body: []byte(body),
			})
		if err != nil {
			log.Fatal(err)
			return
		}
		fmt.Printf("发送消息: %s\n", body)
	}
}
