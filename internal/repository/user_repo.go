package repository
import(
	"gerenxiangmu/internal/entity" // 项目内部的实体包，里面定义了 User 结构体（对应数据库 users 表）

	"gorm.io/gorm" // GORM：Go 最常用的 ORM 库，用来操作数据库而不用手写 SQL
)
type UserRepository struct{
	db *gorm.DB
	//持有一个数据库连接对象（指针），所有方法都通过它访问数据库；小写开头=包外不可直接访问
}
func NewUserRepository(db *gorm.DB) *UserRepository{
	return &UserRepository{db:db}
	//创建结构体并取地址返回；把传入的 db 赋给字段 db
}
func (r *UserRepository) Create(user *entity.User)error{
	// 参数是用户指针；返回 error 表示是否失败
	return  r.db.Create(user).Error //成为为nil
}//方法 r *User..表示接收者 后面函数绑定给它
func (r *UserRepository) FindByUsername (username string) (*entity.User,error){
	// 返回两个值：查到的用户指针 + 错误
	var user entity.User//声明一个空的 User 变量，用来接收查询结果
	err:=r.db.Where("username=?",username).First(&user).Error
	// Where("username = ?", username)：拼接条件 WHERE username = 传入的值；? 是占位符，GORM 会安全绑定参数，防止 SQL 注入
	// First(&user)：取符合条件的第一条记录（按主键排序，加 LIMIT 1），结果写入 user，所以要传地址 &user
	// .Error：取出执行过程中的错误；查不到记录时是 gorm.ErrRecordNotFound
	//where函数就像sql里的哪一行哪一列
	if err!=nil{
		return nil,err
	}
	return &user,nil// 查询成功：返回用户的地址，错误为 nil
}
func (r *UserRepository) FindByID(id uint) (*entity.User, error){
	var user entity.User
	err:=r.db.First(&user,id).Error
	// First(&user, id)：第二个参数是整数时，GORM 当作主键条件，等价于 WHERE id = ? LIMIT 1
	if err!=nil{
		return nil,err
	}
	return &user,nil
}