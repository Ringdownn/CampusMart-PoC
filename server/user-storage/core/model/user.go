package model

import "campusmart/user-storage/kitex_gen/common"

// User 映射 campusmart_user 库的 user 表。
// 列名沿用历史的 camelCase 命名（包括首字母大写的 Nickname）。
type User struct {
	UserID           int64  `gorm:"column:userID;primaryKey;autoIncrement"`
	Username         string `gorm:"column:username"`
	Password         string `gorm:"column:password"`
	Nickname         string `gorm:"column:Nickname"`
	Email            string `gorm:"column:email"`
	Phone            int64  `gorm:"column:phone"`
	ProfileSignature string `gorm:"column:profileSignature"`
	SchoolName       string `gorm:"column:schoolName"`
	StudentID        int64  `gorm:"column:studentID"`
	AvatarURL        string `gorm:"column:avatarURL"`
}

func (User) TableName() string {
	return "user"
}

func (u *User) ToThrift() *common.User {
	if u == nil {
		return nil
	}
	return &common.User{
		UserID:           u.UserID,
		Username:         u.Username,
		Password:         u.Password,
		Nickname:         u.Nickname,
		Email:            u.Email,
		Phone:            u.Phone,
		ProfileSignature: u.ProfileSignature,
		SchoolName:       u.SchoolName,
		StudentID:        u.StudentID,
		AvatarURL:        u.AvatarURL,
	}
}

func FromThrift(u *common.User) *User {
	if u == nil {
		return nil
	}
	return &User{
		UserID:           u.UserID,
		Username:         u.Username,
		Password:         u.Password,
		Nickname:         u.Nickname,
		Email:            u.Email,
		Phone:            u.Phone,
		ProfileSignature: u.ProfileSignature,
		SchoolName:       u.SchoolName,
		StudentID:        u.StudentID,
		AvatarURL:        u.AvatarURL,
	}
}

// UpdateColumns 构造稀疏更新 map，避免零值覆盖已有数据，
// 与 MyBatis-Plus 的 updateById 语义一致。
func (u *User) UpdateColumns() map[string]interface{} {
	cols := map[string]interface{}{}
	if u.Username != "" {
		cols["username"] = u.Username
	}
	if u.Password != "" {
		cols["password"] = u.Password
	}
	if u.Nickname != "" {
		cols["Nickname"] = u.Nickname
	}
	if u.Email != "" {
		cols["email"] = u.Email
	}
	if u.Phone != 0 {
		cols["phone"] = u.Phone
	}
	if u.ProfileSignature != "" {
		cols["profileSignature"] = u.ProfileSignature
	}
	if u.SchoolName != "" {
		cols["schoolName"] = u.SchoolName
	}
	if u.StudentID != 0 {
		cols["studentID"] = u.StudentID
	}
	if u.AvatarURL != "" {
		cols["avatarURL"] = u.AvatarURL
	}
	return cols
}
