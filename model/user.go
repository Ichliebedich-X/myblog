package model

import (
	"encoding/base64"
	"log"
	"my_blog/utils/errmsg"

	"gorm.io/gorm"

	"golang.org/x/crypto/scrypt"
)

// User模型定义
type User struct {
	//gorm.Model 是 GORM 库中定义的一个基础模型结构体，
	//包含了一些常用的字段，用于被其他模型结构体嵌入
	gorm.Model
	// 用户名：varchar(20) 非空，JSON序列化名为username，校验规则：必填、4-12位
	Username string `gorm:"type: varchar(20);not null" json:"username" validate:"required,min=4,max=12" label:"用户名"`
	// 用户名：varchar(20) 非空，JSON序列化名为username，校验规则：必填、4-12位
	Password string `gorm:"type: varchar(20);not null " json:"password" validate:"required,min=6,max=20"label:"密码"`
	// 角色码：int类型，默认值2，JSON序列化名为role，校验规则：必填、大于等于2
	Role int `gorm:"type:int;DEFAULT:2" json:"role"validate:"required,gte=2"label:"角色码"`
}

// 查询用户是否存在
// 返回值：errmsg对应的状态码（1001=用户名已存在，200=成功/不存在）
func CheckUser(name string) (code int) {
	var users User
	//只查询ID字段提升性能
	result := db.Select("id").Where("username = ?", name).First(&users)
	// 正确判断：如果查询无错误且ID>0，说明用户存在
	if result.Error == nil && users.ID > 0 {
		return errmsg.ERROR_USERNAME_USED //1001
	}
	return errmsg.SUCCSE
}

// 添加用户
// 参数：data *User - 要创建的用户数据指针
// 返回值：errmsg对应的状态码（500=失败，200=成功）
func CreateUser(data *User) int {
	data.Password = ScryptPwd(data.Password)
	err := db.Create(&data).Error
	if err != nil {

		return errmsg.ERROR //500
	}
	return errmsg.SUCCSE //200
}

// 查询用户列表
func GetUsers(pageSize int, pageNum int) ([]User, int64) {
	var users []User
	var total int64
	err = db.Limit(pageSize).Offset((pageNum - 1) * pageSize).Find(&users).Count(&total).Error //分页
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, 0
	}
	return users, total
}

// 查询单个用户
func GetUserInfo(id int) (User, int) {
	var user User
	err := db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return user, errmsg.ERROR_USER_NOT_EXIST // 用户不存在
		}
		return user, errmsg.ERROR // 查询异常（500）
	}
	return user, errmsg.SUCCSE // 查询成功（200）
}

// 编辑用户信息(与修改密码分开)
func EditUser(id int, data *User) int {
	var user User
	var maps = make(map[string]interface{})
	maps["username"] = data.Username
	//maps["password"] = data.Password  不要更新密码，以后单独写一个模块
	maps["role"] = data.Role
	err = db.Model(&user).Where("id = ?", id).Updates(maps).Error
	if err != nil {
		return errmsg.ERROR
	}
	return errmsg.SUCCSE
}

// 删除用户
func DeleteUser(id int) int {
	var user User
	err = db.Where("id = ?", id).Delete(&user).Error
	if err != nil {
		return errmsg.ERROR
	}
	return errmsg.SUCCSE
}

// 密码加密
func ScryptPwd(password string) string {
	const KeyLen = 10 //最终生成的哈希值长度（字节）
	//定义盐值（8字节固定值）
	salt := make([]byte, 8)
	salt = []byte{12, 32, 4, 6, 66, 22, 222, 11}
	//密码加密的核心逻辑：
	//[]byte(password)：明文密码转换为字节切片
	//16384：N（CPU / 内存成本因子），值越大，计算越耗时（抗暴力破解能力越强）
	HashPw, err := scrypt.Key([]byte(password), salt, 16384, 8, 1, KeyLen)
	if err != nil {
		log.Fatal(err)
	}
	Fpwd := base64.StdEncoding.EncodeToString(HashPw)
	return Fpwd
}

// 登录验证
func CheckLogin(username, password string) int {
	var user User
	db.Where("username = ?", username).First(&user)
	if user.ID == 0 {
		return errmsg.ERROR_USER_NOT_EXIST
	}
	if ScryptPwd(password) != user.Password {
		return errmsg.ERROR_PASSWORD_WRONG
	}
	if user.Role != 1 {
		return errmsg.ERROR_USER_NO_RIGHT
	}
	return errmsg.SUCCSE
}
