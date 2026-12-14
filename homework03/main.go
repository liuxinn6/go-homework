package main

import (
	"fmt"
	"log"

	"gorm.io/gorm"
)

// 第三次作业从这里开始。这个目录下的 Go 文件都属于 package main，
// 所以 main.go 可以直接调用其他文件的函数，不需要再导入 homework03 包。
// 在项目根目录执行 go run ./homework03，或者在 VS Code 里用 F12 跳到函数定义。
func main() {
	// Go 常把 error 作为最后一个返回值。这里统一处理下面各步骤返回的错误。
	if err := runHomework(); err != nil {
		log.Fatal("第三次作业运行失败，", err)
	}
}

func runHomework() error {
	// 先读 config.yaml，再用配置里的地址和账号连接 MySQL。
	config, err := loadMySQLConfig()
	if err != nil {
		return err
	}
	db, err := openDatabase(config)
	if err != nil {
		return fmt.Errorf("连接 MySQL 失败，%w", err)
	}
	// db 是 GORM 的操作入口，底层连接池类似 Java 中的 DataSource。
	// defer 会等 runHomework 返回时再关闭连接池，下面三道题可以共用它。
	pool, err := db.DB()
	if err != nil {
		return err
	}
	defer pool.Close()

	fmt.Println("第1题  定义模型并建表")
	if err := migrateTables(db); err != nil {
		return fmt.Errorf("建表失败，%w", err)
	}
	fmt.Printf("已连接 MySQL 的 %s 库，users、posts、comments 三张表已就绪。\n", config.Database)

	// 只在第一次运行时准备样例，后续运行会读取已有数据。
	// 保存数据库实际分配的 ID，不假定张三的 ID 一定是 1。
	userID, err := prepareExamples(db)
	if err != nil {
		return fmt.Errorf("准备样例数据失败，%w", err)
	}

	fmt.Println("\n第2题  查询指定用户的文章和评论")
	user, err := findUserWithPosts(db, userID)
	if err != nil {
		return fmt.Errorf("查询用户失败，%w", err)
	}
	fmt.Printf("用户 %s（ID %d），共 %d 篇文章\n", user.Name, user.ID, user.PostCount)
	// 外层循环每次取出一篇文章，内层循环只打印这篇文章的评论。
	for _, post := range user.Posts {
		fmt.Printf("《%s》  %s\n", post.Title, post.Content)
		if len(post.Comments) == 0 {
			fmt.Println("  暂无评论")
		}
		for i, comment := range post.Comments {
			fmt.Printf("  评论 %d  %s\n", i+1, comment.Content)
		}
	}

	fmt.Println("\n第2题  查询全站评论最多的文章")
	best, err := findMostCommentedPost(db)
	if err != nil {
		return fmt.Errorf("查询热门文章失败，%w", err)
	}
	fmt.Printf("《%s》  作者 %s，共 %d 条评论\n", best.Title, best.AuthorName, best.CommentCount)
	fmt.Println("正文", best.Content)

	fmt.Println("\n第3题  观察创建文章和删除评论时的钩子")
	return demoHooks(db, user)
}

// prepareExamples 把两位用户、三篇文章和六条评论保存到 MySQL，方便用 Navicat 查看。
// Transaction 类似 Java 的 @Transactional。回调返回 nil 就提交，返回错误就一起回滚。
// 这样即使准备数据时中途出错，也不会只留下半套样例。
func prepareExamples(db *gorm.DB) (uint, error) {
	var zhang User
	err := db.Transaction(func(tx *gorm.DB) error {
		zhang.Name = "张三"
		// 先按姓名查张三，查不到再创建。&zhang 让 GORM 把用户 ID 写回来。
		result := tx.Where("name = ?", zhang.Name).FirstOrCreate(&zhang)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			// 张三之前已存在，直接使用现有数据，不重复插入或覆盖你在 Navicat 里做的修改。
			return nil
		}

		li := User{Name: "李四"}
		if err := tx.Create(&li).Error; err != nil {
			return err
		}
		if err := addExamplePost(tx, zhang.ID, "Go语言入门", "今天开始学习Go语言。",
			[]string{"写得不错", "学习了", "感谢分享"}); err != nil {
			return err
		}
		if err := addExamplePost(tx, zhang.ID, "Java转Go", "记录Java转Go的学习过程。",
			[]string{"我也是Java转Go的"}); err != nil {
			return err
		}
		return addExamplePost(tx, li.ID, "GORM的使用", "用GORM查询文章和评论。",
			[]string{"很实用", "收藏了"})
	})
	return zhang.ID, err
}

// 先插文章拿到 post.ID，再把这个 ID 写进每条评论的 PostID，建立一对多关系。
func addExamplePost(tx *gorm.DB, userID uint, title, content string, texts []string) error {
	post := Post{UserID: userID, Title: title, Content: content}
	if err := tx.Create(&post).Error; err != nil {
		return err
	}
	for _, text := range texts {
		comment := Comment{PostID: post.ID, Content: text}
		if err := tx.Create(&comment).Error; err != nil {
			return err
		}
	}
	return nil
}

// demoHooks 在独立事务里操作刚创建的演示文章，保留原来的文章和评论。
// 此处故意回滚，类似 Java 的事务测试，方便每次启动都观察相同的变化。
func demoHooks(db *gorm.DB, author User) error {
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()

	fmt.Printf("%s 发文前有 %d 篇文章\n", author.Name, author.PostCount)
	post := Post{UserID: author.ID, Title: "Go并发编程", Content: "练习使用 goroutine。"}
	// 在下一行打断点，再到 homework3-3.go 的 AfterCreate 中打断点，按 F5 观察调用顺序。
	// Create 会自动触发 Post 的钩子，这里不用自己写 author.PostCount++。
	if err := tx.Create(&post).Error; err != nil {
		return err
	}
	// 钩子改的是数据库。要看到最新数字，需要再查一次用户。
	if err := tx.First(&author, author.ID).Error; err != nil {
		return err
	}
	fmt.Printf("发表《%s》后有 %d 篇文章\n", post.Title, author.PostCount)

	// 只对刚才的演示文章新增两条评论，后面也只删除这两条。
	first := Comment{PostID: post.ID, Content: "第一个问题"}
	second := Comment{PostID: post.ID, Content: "第二个问题"}
	if err := tx.Create(&first).Error; err != nil {
		return err
	}
	if err := tx.Create(&second).Error; err != nil {
		return err
	}
	if err := printCommentStatus(tx, post.ID, "删除前"); err != nil {
		return err
	}

	// Create 已经把自增 ID 写回 first 和 second。传整个对象，钩子还能读到 PostID。
	if err := tx.Delete(&first).Error; err != nil {
		return err
	}
	if err := printCommentStatus(tx, post.ID, "删除第一条后"); err != nil {
		return err
	}
	if err := tx.Delete(&second).Error; err != nil {
		return err
	}
	if err := printCommentStatus(tx, post.ID, "删除最后一条后"); err != nil {
		return err
	}
	fmt.Println("演示结束，退出时回滚第3题的临时操作，保留第2题的样例。")
	return nil
}

// 一边查真实评论列表，一边读取文章的状态字段，观察它们是否一致。
func printCommentStatus(tx *gorm.DB, postID uint, step string) error {
	var post Post
	if err := tx.Preload("Comments").First(&post, postID).Error; err != nil {
		return err
	}
	fmt.Printf("%s，剩余 %d 条评论，文章状态为%s\n", step, len(post.Comments), post.CommentStatus)
	return nil
}
