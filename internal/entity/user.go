// gorm根据这个在mysql创建suers表
package entity

import "time"

type User struct {
	ID uint `gorm:"primaryKey;" json:"id"`
	//go里uint型变量id // 创建mysql主键id //返回给前端的json名字为id
	Username string `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	//            /创建类型 最多50个字符 唯一索引 不为空
	PasswordHash string `gorm:"type:varchar(255);not null;" json:"-"`
	//创建类型 哈希表 最多255个字符 不为空  //返回给前端的json不显示
	Nickname string `gorm:"type:varchar(50);not null;"   json:"nickname"`
	//创建类型  go代码里的昵称最多50个字符 不为空  //返回给前端的json名字为nickname
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	//创建时间  自动创建时间  //返回给前端的json名字为created_at
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
	//更新时间  自动更新时间
}
