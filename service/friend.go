package service

import (
	"github.com/gin-gonic/gin"
	"goChat/model"
	"goChat/pkg/db"
	"goChat/pkg/util"
	"net/http"
)

// AddFriend 添加好友
func AddFriend(c *gin.Context) {
	// 参数验证
	friendIdStr := c.PostForm("friend_id")
	friendId := util.StrToUint1(friendIdStr)
	if friendId == 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数不正确",
		})
		return
	}
	// 获取自己的信息
	uc := c.MustGet("user_claims").(*util.UserClaims)
	if uc.UserId == friendId {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "不能添加自己为好友",
		})
		return
	}
	// 查询用户是否存在
	user := new(model.User)
	err := db.DB.Model(&model.User{}).Where("id = ?", friendId).First(user).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "好友不存在",
		})
		return
	}
	// 查询是否已建立好友关系
	var cnt int64
	err = db.DB.Model(&model.Friend{}).Where("user_id = ? and friend_id = ?", uc.UserId, friendId).
		Or("friend_id = ? and user_id = ?", uc.UserId, friendId). // 反查
		Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误:" + err.Error(),
		})
		return
	}
	if cnt > 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "请勿重复添加",
		})
		return
	}

	// 建立好友关系
	friend := &model.Friend{
		UserID:   uc.UserId,
		FriendID: friendId,
	}
	err = db.DB.Create(friend).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误:" + err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "好友添加成功",
	})
}
