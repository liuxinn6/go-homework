package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"github.com/zalando/go-keyring"
	"go.yaml.in/yaml/v3"
	"golang.org/x/term"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// MySQLConfig 类似 Spring Boot 用 @ConfigurationProperties 绑定的配置类。
// 字段名要大写开头，YAML 解析器才能给它赋值。右边的标签指定配置文件里的键名。
type MySQLConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	Charset  string `yaml:"charset"`
}

// loadMySQLConfig 读取 config.yaml。可以从项目根目录运行 go run ./homework03，
// 也可以先进入 homework03 目录，再运行 go run .。
func loadMySQLConfig() (MySQLConfig, error) {
	var config struct {
		MySQL MySQLConfig `yaml:"mysql"`
	}

	file, err := os.Open(filepath.Join("homework03", "config.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		file, err = os.Open("config.yaml")
	}
	if err != nil {
		return MySQLConfig{}, fmt.Errorf("打开第三次作业的 config.yaml 失败，%w", err)
	}
	defer file.Close()

	// 例如 yaml 中 mysql 下面的 host 会填入 config.MySQL.Host。
	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true) // 配置项拼错时直接报错，避免使用错误的连接参数。
	if err := decoder.Decode(&config); err != nil {
		return MySQLConfig{}, errors.New("无法解析 config.yaml，请检查字段名、端口和缩进")
	}

	c := config.MySQL
	// 保留之前的 PowerShell 用法，环境变量只覆盖本次运行的配置。
	if user := os.Getenv("HOMEWORK03_MYSQL_USER"); user != "" && user != c.Username {
		c.Username = user
		c.Password = "" // 切换账号时不能沿用另一个账号的密码。
	}
	if password := os.Getenv("HOMEWORK03_MYSQL_PASSWORD"); password != "" {
		c.Password = password
	}
	if c.Host == "" || c.Port < 1 || c.Port > 65535 || c.Username == "" || c.Database == "" || c.Charset == "" {
		return MySQLConfig{}, errors.New("请检查 config.yaml 中的 host、port、username、database 和 charset")
	}
	return c, nil
}

// connectMySQL 相当于用 JDBC 连接串创建数据源。这里由驱动拼接连接串，避免手动拼错。
func connectMySQL(c MySQLConfig) (*gorm.DB, error) {
	cfg := driver.NewConfig()
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
	cfg.DBName = c.Database
	cfg.User = c.Username
	cfg.Passwd = c.Password
	cfg.ParseTime = true // 把 MySQL 的 DATETIME 读成 Go 的 time.Time。
	cfg.Loc = time.Local
	cfg.Timeout = 5 * time.Second
	cfg.Params = map[string]string{"charset": c.Charset}

	return gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{})
}

// openDatabase 优先使用明确配置的密码。留空时在本机查找上次登录的凭据。
// 凭据按用户、服务器和端口区分，换了服务器就不会把原来的密码发过去。
func openDatabase(c MySQLConfig) (*gorm.DB, error) {
	if c.Password != "" {
		return connectMySQL(c)
	}

	const service = "go-homework/homework03/mysql"
	account := fmt.Sprintf("%s@%s:%d", c.Username, c.Host, c.Port)
	saved, err := keyring.Get(service, account)
	if err == nil {
		c.Password = saved
		db, err := connectMySQL(c)
		// MySQL 返回 1045 表示登录被拒绝，可能是改过密码。其他错误直接返回。
		var mysqlErr *driver.MySQLError
		if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1045 {
			return db, err
		}
		fmt.Println("保存的密码已失效，请重新登录。")
	}

	// 首次运行在终端输入密码，输入时屏幕不显示字符。
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return nil, errors.New("请先在终端运行 go run ./homework03 输入一次 MySQL 密码，或设置 HOMEWORK03_MYSQL_PASSWORD")
	}
	fmt.Printf("请输入 %s 的 MySQL 密码（登录成功后由本机记住）  ", account)
	password, err := term.ReadPassword(fd)
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("读取密码失败，%w", err)
	}

	// 先验证登录，成功后再保存，避免把输错的密码记住。
	c.Password = string(password)
	db, err := connectMySQL(c)
	if err != nil {
		return nil, err
	}
	if err := keyring.Set(service, account, c.Password); err != nil {
		fmt.Println("已连接 MySQL，但系统未能保存凭据，下次运行仍需输入密码。")
	} else {
		fmt.Println("密码已保存在本机的系统凭据管理器中。")
	}
	return db, nil
}
