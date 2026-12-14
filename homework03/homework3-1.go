package main

import (
	"time"

	"gorm.io/gorm"
)

// 第1题  定义博客系统的模型并创建数据库表
// 用 GORM 定义用户 User、文章 Post、评论 Comment 三个模型。
// 一个用户可以发表多篇文章，一篇文章可以有多条评论，这两组关系都是一对多。
// 再让 GORM 根据这三个模型，在 MySQL 中创建对应的表和外键。
//
// Go 的 struct 可以类比 Java 的实体类。字段后面反引号里的 gorm 标签，
// 作用类似 JPA 的 @Id、@Column、@OneToMany 等注解，用来说明字段怎样映射到表。

// User 对应 users 表，一行代表一个用户。
// 标签里的 comment 会写进 MySQL，打开 Navicat 的“设计表”就可以看到字段注释。
// Posts 和 Comments 只用来接收关联数据，在数据库中没有对应的列。
type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement;comment:用户ID（自增主键）"` // uint 是无符号整数。新增用户时由 MySQL 生成主键。
	Name      string    `gorm:"size:100;not null;comment:用户姓名"`              // 用户名，最多 100 个字符。
	PostCount int       `gorm:"not null;default:0;comment:已发表的文章总数"`         // 对应 post_count 列。第3题会在发文章时自动加 1。
	Posts     []Post    `gorm:"foreignKey:UserID"`                           // 类似 Java 的 List<Post>，装这个用户的所有文章。
	CreatedAt time.Time `gorm:"comment:用户创建时间"`                              // GORM 创建记录时自动填写时间，对应 created_at 列。
}

// Post 对应 posts 表，一行代表一篇文章。
// 例如张三的 ID 是 1，他写了两篇文章。这两行的 id 各不相同，但 user_id 都是 1。
// 上面的 Posts 用来接收关联查询的结果。数据库靠 posts.user_id 保存归属关系，users 表里没有 posts 列。
type Post struct {
	ID            uint      `gorm:"primaryKey;autoIncrement;comment:文章ID（自增主键）"`
	UserID        uint      `gorm:"not null;index;comment:作者ID，关联 users.id"`            // 外键，指向 users.id。index 方便按作者找文章。
	Title         string    `gorm:"size:255;not null;comment:文章标题"`                     // 标题
	Content       string    `gorm:"type:text;not null;comment:文章正文"`                    // 正文可以较长，用 MySQL 的 TEXT 类型。
	CommentStatus string    `gorm:"size:16;not null;default:无评论;comment:评论状态（有评论或无评论）"` // 新文章还没有评论。
	Comments      []Comment `gorm:"foreignKey:PostID"`                                  // 类似 List<Comment>，装这篇文章的所有评论。
	CreatedAt     time.Time `gorm:"comment:文章发布时间"`
}

// Comment 对应 comments 表。比如 PostID 是 8，就说明这条评论属于第 8 号文章。
type Comment struct {
	ID        uint      `gorm:"primaryKey;autoIncrement;comment:评论ID（自增主键）"`
	PostID    uint      `gorm:"not null;index;comment:所属文章ID，关联 posts.id"` // 外键，指向 posts.id。
	Content   string    `gorm:"type:text;not null;comment:评论内容"`
	CreatedAt time.Time `gorm:"comment:评论发表时间"`
}

// migrateTables 接收 GORM 的数据库连接对象，返回 nil 表示建表成功，有问题就把错误交给调用方。
// &User{} 表示创建一个空的 User 并传入它的地址。GORM 读取结构体定义来建表，不会插入空用户。
// AutoMigrate 会创建缺少的表、列、索引和外键，重复运行时不需要先清空数据。
func migrateTables(db *gorm.DB) error {
	// 每张表的名字和用途不同，分别设置建表时的 COMMENT，按用户、文章、评论的顺序建表。
	// 这里的表注释显示在 Navicat 的表列表中，结构体里的 comment 则说明每个字段的含义。
	if err := db.Set("gorm:table_options", "COMMENT='用户表'").AutoMigrate(&User{}); err != nil {
		return err
	}
	if err := db.Set("gorm:table_options", "COMMENT='文章表'").AutoMigrate(&Post{}); err != nil {
		return err
	}
	return db.Set("gorm:table_options", "COMMENT='评论表'").AutoMigrate(&Comment{})
}
