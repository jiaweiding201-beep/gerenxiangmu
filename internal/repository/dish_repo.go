package repository // 声明本文件属于 repository 包（仓储层：只负责和数据库打交道）

import ( // 导入依赖
	"gerenxiangmu/internal/entity" // 项目内部实体包，里面定义了 Dish 结构体（对应数据库 dishes 表）

	"gorm.io/gorm" // GORM：Go 的 ORM 库，用来操作数据库而不用手写 SQL
)

// DishRepository 菜品仓储：封装所有和菜品表相关的数据库操作
type DishRepository struct { // 定义结构体类型
	db *gorm.DB // 持有数据库连接对象，所有方法通过它访问数据库
}

// NewDishRepository 构造函数：创建并初始化 DishRepository
func NewDishRepository(db *gorm.DB) *DishRepository { // 接收外部传入的数据库连接，返回仓储指针
	return &DishRepository{db: db} // 创建结构体并取地址返回，把 db 存进字段（依赖注入）
}

// ListVisible 查询当前可见的菜品：
// 未登录(userID==0) -> 只看系统默认菜
// 已登录(userID>0)  -> 看系统默认菜 + 自己添加的菜
func (r *DishRepository) ListVisible(userID uint, category, keyword string) ([]entity.Dish, error) { // userID 来自 JWT 中间件（游客为 0）；category 分类筛选；keyword 搜索关键字；category, keyword 都是 string 的简写写法；返回菜品切片 + 错误
	query := r.db.Model(&entity.Dish{}) // 创建一个针对 dishes 表的查询构造器（Model 指定操作哪张表），后面可以不断追加条件，此时还没真正执行 SQL

	if userID > 0 { // 已登录用户
		query = query.Where("is_default = ? OR user_id = ?", true, userID) // 条件：是系统默认菜 或者 属于该用户自己的菜；? 占位符由后面的参数按顺序填充，防 SQL 注入
	} else { // 游客
		query = query.Where("is_default = ?", true) // 只能看系统默认菜
	}

	if category != "" { // 如果传了分类（非空才筛选，空表示不限分类）
		query = query.Where("category = ?", category) // 追加条件 AND category = 传入值；多次 Where 之间是 AND 关系
	}
	if keyword != "" { // 如果传了搜索关键字
		query = query.Where("name LIKE ?", "%"+keyword+"%") // 模糊查询：名称包含关键字；% 是通配符，前后都加表示"任意位置包含"
	}

	var dishes []entity.Dish // 声明菜品切片，用来接收查询结果（多条记录用切片）
	err := query.Order("is_default DESC, id ASC").Find(&dishes).Error
	// Order：排序，默认菜在前（is_default DESC，true 排前面），同类内按 id 从小到大
	// Find(&dishes)：真正执行 SELECT，把所有符合条件的记录写入 dishes（传地址才能写入）
	// .Error：取出执行错误；Find 查不到时不报错，只是返回空切片
	return dishes, err // 直接返回结果和错误（不用判断 err，调用方自己处理；出错时 dishes 为空）
}

// Create 新增菜品 creat是gorm自带的函数 相当于insert
func (r *DishRepository) Create(dish *entity.Dish) error { // 参数用指针，插入后 GORM 会把自增 ID 回填到原对象
	return r.db.Create(dish).Error // 执行 INSERT；.Error 成功为 nil
}

// FindByID 根据主键 ID 查单个菜品
func (r *DishRepository) FindByID(id uint) (*entity.Dish, error) { // 返回菜品指针 + 错误
	var dish entity.Dish // 声明空变量接收结果
	err := r.db.First(&dish, id).Error // First 的第二个参数是整数时当主键条件，等价于 WHERE id = ? LIMIT 1；查不到返回 gorm.ErrRecordNotFound
	if err != nil { // 出错或没查到
		return nil, err // 返回 nil 菜品 + 错误
	}
	return &dish, nil // 成功：返回菜品地址 + nil 错误
}

// DeleteByID 根据主键 ID 删除菜品
func (r *DishRepository) DeleteByID(id uint) error { // 只需返回 error，不需要返回数据
	return r.db.Delete(&entity.Dish{}, id).Error // &entity.Dish{} 告诉 GORM 删哪张表（空对象只用来确定类型）；id 是主键条件，等价于 DELETE FROM dishes WHERE id = ?；若 Dish 有 DeletedAt 字段则是软删除
}