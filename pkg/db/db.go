package db

import (
	"fmt"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB = Init()
var RDB = InitRdb()

func Init() *gorm.DB {
	dsn := "root:root@tcp(127.0.0.1:3306)/go_chat?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("gorm init Error: ", err)
	}
	//db.AutoMigrate(&model.Group{}, &model.Message{}, &model.User{},
	//	&model.GroupUser{}, &model.Friend{}, &model.UID{})
	return db

}

func InitRdb() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     "127.0.0.1:6379", // redis 修改地址
		Password: "",               // no password set
		DB:       0,                // use default DB
	})
}
