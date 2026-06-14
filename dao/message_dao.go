package dao

import (
	"fmt"
	"goChat/model"
	"goChat/pkg/db"
	"goChat/pkg/protocol/pb"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const MessageLimit = 50

func ProtoMarshalToMessage(data []byte) []*model.Message {
	var messages []*model.Message
	mqMessages := &pb.MQMessages{}
	err := proto.Unmarshal(data, mqMessages)
	if err != nil {
		fmt.Println("json.Unmarshal(mqMessages) 失败,err:", err)
		return nil
	}
	for _, mqMessage := range mqMessages.Messages {
		message := &model.Message{
			UserID:      uint(mqMessage.UserId),
			SenderID:    uint(mqMessage.SenderId),
			SessionType: int8(mqMessage.SessionType),
			ReceiverId:  uint(mqMessage.ReceiverId),
			MessageType: int8(mqMessage.MessageType),
			Content:     mqMessage.Content,
			Seq:         uint(mqMessage.Seq),
			SendTime:    mqMessage.SendTime.AsTime(),
		}
		messages = append(messages, message)
	}
	return messages
}

func CreateMessage(message ...*model.Message) error {
	return db.DB.Create(message).Error
}
func MessageToProtoMarshal(messages ...*model.Message) []byte {
	if len(messages) == 0 {
		return nil
	}
	var mqMessage []*pb.MQMessage
	for _, message := range messages {
		mqMessage = append(mqMessage, &pb.MQMessage{
			UserId:      uint64(message.UserID),
			SenderId:    uint64(message.SenderID),
			SessionType: int32(message.SessionType),
			ReceiverId:  uint64(message.ReceiverId),
			MessageType: int32(message.MessageType),
			Content:     message.Content,
			Seq:         uint64(message.Seq),
			SendTime:    timestamppb.New(message.SendTime),
		})
	}
	bytes, err := proto.Marshal(&pb.MQMessages{Messages: mqMessage})
	if err != nil {
		fmt.Println("json.Marshal(messages) 失败,err:", err)
		return nil
	}
	return bytes
}

func ListByUserIdAndSeq(userId, seq uint, limit int) ([]model.Message, bool, error) {
	var cnt int64
	err := db.DB.Model(&model.Message{}).Where("user_id = ? and seq > ?", userId, seq).
		Count(&cnt).Error
	if err != nil {
		return nil, false, err
	}
	if cnt == 0 {
		return nil, false, nil
	}

	var messages []model.Message
	err = db.DB.Model(&model.Message{}).Where("user_id = ? and seq > ?", userId, seq).
		Limit(limit).Order("seq ASC").Find(&messages).Error
	if err != nil {
		return nil, false, err
	}
	return messages, cnt > int64(limit), nil
}
func MessagesToPB(messages []model.Message) []*pb.Message {
	pbMessages := make([]*pb.Message, 0, len(messages))
	for _, message := range messages {
		pbMessages = append(pbMessages, &pb.Message{
			SessionType: pb.SessionType(message.SessionType),
			ReceiverId:  uint64(message.ReceiverId),
			SenderId:    uint64(message.SenderID),
			MessageType: pb.MessageType(message.MessageType),
			Content:     message.Content,
			Seq:         uint64(message.Seq),
		})
	}
	return pbMessages
}
