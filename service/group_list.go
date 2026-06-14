package service

import (
	"github.com/gin-gonic/gin"
	"goChat/cache"
	"goChat/model"
	"goChat/pkg/db"
	"goChat/pkg/util"
	"net/http"
)

func GroupUserList(c *gin.Context) {
	//1  判断用户是否为合法用户（这里没有做合法用户只做了鉴权）
	//2  判断群是否存在
	group_id := c.PostForm("group_id")
	groupId := util.StrToUint1(group_id)
	var group model.Group
	result := db.DB.Where("id = ?", groupId).Find(&group)
	if result.Error != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统繁忙，请稍后再试",
		})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "群组不存在",
		})
		return
	}
	//3  判断用户是否为该群成员
	uc := c.MustGet("user_claims").(*util.UserClaims)
	var cnt int64
	err := db.DB.Model(&model.GroupUser{}).
		Where("user_id = ? and group_id = ?", uc.UserId, groupId).
		Count(&cnt).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误:" + err.Error(),
		})
		return
	}
	if cnt <= 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "用户不属于该群",
		})
		return
	}
	//4  返回群列表
	ids, err := cache.GetGroupUserList(groupId)
	if err != nil {
		//这里取不到值可能是redis过期了需要从数据库中再次获取存入redis
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误:" + err.Error(),
		})
		return
	}
	var idsStr []string
	for _, id := range ids {
		idsStr = append(idsStr, util.UintToStr(id))
	}
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "请求成功",
		"data": gin.H{
			"ids": idsStr,
		},
	})
}
