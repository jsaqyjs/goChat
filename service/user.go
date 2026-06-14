package service

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"goChat/dto"
	"goChat/model"
	"goChat/pkg/db"
	"goChat/pkg/util"
	"gorm.io/gorm"
	"net/http"
)

// Register 注册
func Register(c *gin.Context) {
	// 获取参数并验证
	ur := new(dto.UserRequest)
	err := c.ShouldBindJSON(ur)
	if err != nil {
		c.JSON(http.StatusOK,
			gin.H{"code": -1,
				"msg": "参数异常" + err.Error()})
		return
	}
	if ur.Username == "" || ur.Password == "" {
		c.JSON(http.StatusOK,
			gin.H{"code": -1,
				"msg": "必填信息位空"})
		return
	}
	// 查询邮箱是否已存在
	var cnt int64
	err = db.DB.Model(&model.User{}).Where("email = ?", ur.Email).Count(&cnt).Error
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
			"msg":  "账号已被注册",
		})
		return
	}
	// 插入用户信息
	ub := &model.User{
		Email:    ur.Email,
		Nickname: ur.Username,
		Password: util.GetMD5(ur.Password),
	}
	err = db.DB.Create(ub).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误" + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "注册",
		//"data": gin.H{
		//	"token": token,
		//	"id":    util.UintToStr(ub.ID),
		//},
	})
}

// Login 登录
func Login(c *gin.Context) {
	// 验证参数
	email := c.PostForm("email")
	password := c.PostForm("password")
	fmt.Println(email, password)
	if email == "" || password == "" {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "参数不正确",
		})
		return
	}

	// 验证账号名和密码是否正确
	password = util.GetMD5(password)
	data := new(model.User)
	err := db.DB.Where("email = ? AND password = ? ", email, password).First(&data).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusOK, gin.H{
				"code": -1,
				"msg":  "邮箱或密码错误",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "Get UserBasic Error:" + err.Error(),
		})
		return
	}
	// 生成 token
	token, err := util.GenerateToken(data.ID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"code": -1,
			"msg":  "系统错误:" + err.Error(),
		})
		return
	}

	// 发放 token
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "登录成功",
		"data": gin.H{
			"token":   token,
			"user_id": util.UintToStr(data.ID),
		},
	})
}
