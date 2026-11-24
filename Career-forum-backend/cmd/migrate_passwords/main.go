// 一次性迁移脚本：把数据库里旧格式的密码全部升级成 bcrypt
//
// 用法（在 Career-forum-backend 目录下执行）：
//
//	go run ./cmd/migrate_passwords config.yaml           只检查，不修改数据库
//	go run ./cmd/migrate_passwords config.yaml -apply    真正执行迁移
//
// 执行前建议先备份 users 表：CREATE TABLE users_backup AS SELECT * FROM users;
// 迁移完成并确认能正常登录后，务必删除备份表（里面是旧格式密码，可以被还原）：DROP TABLE users_backup;
package main

import (
	"fmt"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"web-app/pkg/password"
	"web-app/settings"
)

type userRow struct {
	UserID   int64  `db:"user_id"`
	Username string `db:"username"`
	Password string `db:"password"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run ./cmd/migrate_passwords config.yaml [-apply]")
		os.Exit(1)
	}
	apply := len(os.Args) > 2 && os.Args[2] == "-apply"

	if err := settings.Init(os.Args[1]); err != nil {
		fmt.Println("读取配置失败:", err)
		os.Exit(1)
	}
	cfg := settings.Conf.MySQLConfig
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)
	db, err := sqlx.Connect("mysql", dsn)
	if err != nil {
		fmt.Println("连接数据库失败:", err)
		os.Exit(1)
	}
	defer db.Close()

	var users []userRow
	if err := db.Select(&users, "select user_id, username, password from users"); err != nil {
		fmt.Println("查询用户失败:", err)
		os.Exit(1)
	}

	var already, todo, unknown, done int
	for _, u := range users {
		if password.IsBcrypt(u.Password) {
			already++
			continue
		}
		plain, ok := password.RecoverLegacy(u.Password)
		if !ok {
			unknown++
			fmt.Printf("  无法识别的密码格式，跳过：%s\n", u.Username)
			continue
		}
		todo++
		if !apply {
			continue
		}
		hashed, err := password.Hash(plain)
		if err != nil {
			fmt.Printf("  加密失败：%s：%v\n", u.Username, err)
			continue
		}
		if _, err := db.Exec("update users set password=? where user_id=?", hashed, u.UserID); err != nil {
			fmt.Printf("  更新失败：%s：%v\n", u.Username, err)
			continue
		}
		done++
	}

	fmt.Printf("共 %d 个用户：已是 bcrypt %d 个，需要迁移 %d 个，无法识别 %d 个\n", len(users), already, todo, unknown)
	if apply {
		fmt.Printf("已迁移 %d 个\n", done)
	} else if todo > 0 {
		fmt.Println("这次只做了检查。确认无误后加上 -apply 参数执行迁移。")
	}
}
