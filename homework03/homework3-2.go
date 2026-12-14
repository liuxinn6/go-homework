package main

import "gorm.io/gorm"

// 第2题 关联查询
// 1. 按用户 ID 查询这个人发表的所有文章，并带上每篇文章下的所有评论。
// 2. 在全部用户的文章中，找出评论最多的一篇，返回文章信息、作者姓名和评论数。

// findUserWithPosts 的入参是数据库连接和用户 ID，返回用户对象和可能发生的错误。
// 可以对照 Java 来看。User 里有 List<Post>，每个 Post 里又有 List<Comment>。
// 例如 user.Posts[0].Comments 表示这个用户第一篇文章下的所有评论。
func findUserWithPosts(db *gorm.DB, userID uint) (User, error) {
	var user User

	// 把排序规则存到变量里，下面查询文章和评论时各用一次。
	// 传给 Preload 时只写 orderByID，等 GORM 准备好对应的查询再调用它。
	orderByID := func(query *gorm.DB) *gorm.DB {
		return query.Order("id ASC")
	}

	// Preload 里填的是 Go 结构体的字段名。Posts.Comments 表示再往下查一层。
	// First 按主键找用户，&user 把地址交给 GORM，让它把查到的数据填进 user。
	// 例如张三写了两篇文章，ID 分别为 3 和 8，整个过程相当于下面三条 SQL。
	//   SELECT * FROM users WHERE id = ? LIMIT 1;
	//   SELECT * FROM posts WHERE user_id = ? ORDER BY id ASC;
	//   SELECT * FROM comments WHERE post_id IN (3, 8) ORDER BY id ASC;
	// 最后一次查询把两篇文章的评论一起查出，GORM 再按 post_id 分到各自的文章里。
	err := db.Preload("Posts", orderByID).
		Preload("Posts.Comments", orderByID).
		First(&user, userID).Error

	// 用户不存在时，err 是 gorm.ErrRecordNotFound。用户存在但没发过文章时，
	// 查询依然成功，err 为 nil，len(user.Posts) 为 0。
	return user, err
}

// PostSummary 类似 Java 中专门接收查询结果的 DTO，无需单独建表。
// 嵌入 Post 可以直接用 summary.Title 读取文章标题。下面两项接收 SQL 中的同名别名。
type PostSummary struct {
	Post
	AuthorName   string
	CommentCount int64
}

// findMostCommentedPost 查的是整个博客系统，所以这里不传用户 ID。
// 对照下面的 MySQL 语句，就能看出每个 GORM 方法对应哪一段。
//
//	SELECT posts.*, users.name AS author_name, COUNT(comments.id) AS comment_count
//	FROM posts
//	JOIN users ON users.id = posts.user_id
//	LEFT JOIN comments ON comments.post_id = posts.id
//	GROUP BY posts.id, users.name
//	ORDER BY comment_count DESC, posts.id ASC
//	LIMIT 1;
func findMostCommentedPost(db *gorm.DB) (PostSummary, error) {
	var summary PostSummary

	// Model 指定从文章表开始查。第一步找到作者，第二步把每条评论接到对应文章上。
	// LEFT JOIN 会保留没有评论的文章，此时 comments.id 为 NULL。
	// COUNT(comments.id) 会跳过 NULL，得到 0。如果用 COUNT(*) 就会把这一行也算进去。
	// Group 把同一篇文章的记录合起来统计。评论数相同时，优先选 ID 较小的文章。
	err := db.Model(&Post{}).
		Select("posts.*, users.name AS author_name, COUNT(comments.id) AS comment_count").
		Joins("JOIN users ON users.id = posts.user_id").
		Joins("LEFT JOIN comments ON comments.post_id = posts.id").
		Group("posts.id, users.name").
		Order("comment_count DESC, posts.id ASC").
		Take(&summary).Error

	// Take 按上面的排序只取一篇。库里一篇文章都没有时，返回 gorm.ErrRecordNotFound。
	return summary, err
}
