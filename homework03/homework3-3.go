package main

import (
	"errors"

	"gorm.io/gorm"
)

// 第3题  用钩子自动更新统计信息
// 1. 给 Post 添加钩子，每次创建文章后，自动把作者的文章数量加 1。
// 2. 给 Comment 添加钩子，每次删除评论后，检查这篇文章还剩几条评论。
//    如果剩余数量为 0，就把文章的评论状态改为“无评论”。
//
// 钩子类似 Java JPA 的 @PostPersist、@PostRemove。GORM 根据方法名和参数识别它们。
// 例如调用 db.Create(&post) 时，GORM 先插入文章，再调用这篇文章的 AfterCreate 方法。
// 钩子里的 tx 让后面的操作和原来的写入使用同一个事务。按 GORM 默认设置，
// 返回 nil 表示这一步成功，返回错误会让整个事务回滚，避免文章已发布而数量没更新。

const (
	NoComments  = "无评论"
	HasComments = "有评论"
)

// (post *Post) 类似 Java 实例方法里的 this，指向刚刚创建的文章。
// post.ID 是文章自己的编号。要给作者增加文章数，需要用 post.UserID 去 users 表里找人。
func (post *Post) AfterCreate(tx *gorm.DB) error {
	if post.UserID == 0 {
		return errors.New("创建文章时缺少作者 ID")
	}

	// 对应 SQL 为 UPDATE users SET post_count = post_count + 1 WHERE id = ?
	// 让 MySQL 直接完成加法。即使同一作者同时发了两篇文章，两次加 1 也都能生效。
	// Model 选表，Where 指定作者，UpdateColumn 只更新指定列，Error 把执行错误返回给 GORM。
	return tx.Model(&User{}).
		Where("id = ?", post.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + 1")).Error
}

// 新文章的默认状态是“无评论”。补上新增评论这一步，方便观察删除前后的状态变化。
// 两个 AfterCreate 名字一样，接收者分别是 *Post 和 *Comment，GORM 会按模型调用对应的方法。
func (comment *Comment) AfterCreate(tx *gorm.DB) error {
	if comment.PostID == 0 {
		return errors.New("新增评论时缺少文章 ID")
	}

	return tx.Model(&Post{}).
		Where("id = ?", comment.PostID).
		UpdateColumn("comment_status", HasComments).Error
}

// AfterDelete 在评论从表中删除之后触发。删除前要先查出完整的评论，再调用 db.Delete(&comment)，
// 这样即使数据库里已经没有这一行，内存中的 comment.PostID 仍然告诉我们该检查哪一篇文章。
func (comment *Comment) AfterDelete(tx *gorm.DB) error {
	if comment.PostID == 0 {
		return errors.New("删除评论时缺少文章 ID，请先查出要删除的评论")
	}

	// 对应 SQL 为 SELECT COUNT(*) FROM comments WHERE post_id = ?
	// GORM 的 Count 要求传入 *int64，所以用 &remaining 把变量的地址给它，让它写入结果。
	var remaining int64
	err := tx.Model(&Comment{}).
		Where("post_id = ?", comment.PostID).
		Count(&remaining).Error
	if err != nil {
		// 查询出错时不能把 remaining 的初始值 0 当成真实的评论数量。
		return err
	}

	// 原来有两条，删完还剩一条，就保持“有评论”，到这里结束。
	if remaining > 0 {
		return nil
	}

	// 删掉最后一条时，只修改这条评论所属文章的状态。
	return tx.Model(&Post{}).
		Where("id = ?", comment.PostID).
		UpdateColumn("comment_status", NoComments).Error
}
