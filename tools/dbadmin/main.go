// dbadmin 是随包发布的数据库辅助工具：列出/删除 NexForum 相关数据库。
// 只读 config/config.yaml 的 database 段；仅允许删除名称匹配 ^[a-z][a-z0-9_]{1,62}$ 的库，
// 并拒绝系统库。用法：dbadmin list | dbadmin drop <db> [<db>...]
package main

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

type dbConf struct {
	Type     string `yaml:"type"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Name     string `yaml:"name"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
}

var nameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,62}$`)

var protected = map[string]bool{
	"postgres": true, "template0": true, "template1": true,
	"mysql": true, "information_schema": true, "performance_schema": true, "sys": true,
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	conf, err := loadConf()
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取 config/config.yaml 失败:", err)
		os.Exit(1)
	}
	db, err := sql.Open(driverName(conf.Type), dsn(conf, adminDB(conf)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "连接数据库失败:", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		fmt.Fprintln(os.Stderr, "连接数据库失败:", err)
		os.Exit(1)
	}
	switch os.Args[1] {
	case "list":
		names, err := list(db, conf.Type)
		if err != nil {
			fmt.Fprintln(os.Stderr, "列库失败:", err)
			os.Exit(1)
		}
		for _, n := range names {
			fmt.Println(n)
		}
	case "drop":
		if len(os.Args) < 3 {
			usage()
		}
		for _, name := range os.Args[2:] {
			if !nameRe.MatchString(name) || protected[strings.ToLower(name)] {
				fmt.Fprintf(os.Stderr, "拒绝删除非法/系统库: %s\n", name)
				os.Exit(1)
			}
		}
		for _, name := range os.Args[2:] {
			if err := drop(db, conf.Type, name); err != nil {
				fmt.Fprintf(os.Stderr, "删除 %s 失败: %v\n", name, err)
				os.Exit(1)
			}
			fmt.Println("dropped", name)
		}
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: dbadmin list | dbadmin drop <db> [<db>...]")
	os.Exit(2)
}

func loadConf() (dbConf, error) {
	var c dbConf
	raw, err := os.ReadFile("config/config.yaml")
	if err != nil {
		return c, err
	}
	var root struct {
		Database dbConf `yaml:"database"`
	}
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return c, err
	}
	return root.Database, nil
}

func driverName(t string) string {
	if t == "postgres" || t == "postgresql" {
		return "pgx"
	}
	return "mysql"
}

func adminDB(c dbConf) string {
	if driverName(c.Type) == "pgx" {
		return "postgres"
	}
	return ""
}

func dsn(c dbConf, dbname string) string {
	if driverName(c.Type) == "pgx" {
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			c.Host, c.Port, c.User, c.Password, dbname)
	}
	addr := fmt.Sprintf("tcp(%s:%d)/%s?parseTime=true&charset=utf8mb4", c.Host, c.Port, dbname)
	return fmt.Sprintf("%s:%s@%s", c.User, c.Password, addr)
}

func list(db *sql.DB, typ string) ([]string, error) {
	var q string
	if driverName(typ) == "pgx" {
		q = "SELECT datname FROM pg_database WHERE NOT datistemplate AND datname <> 'postgres' ORDER BY datname"
	} else {
		q = "SHOW DATABASES"
	}
	rows, err := db.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		if protected[strings.ToLower(n)] {
			continue
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func drop(db *sql.DB, typ, name string) error {
	if driverName(typ) == "pgx" {
		_, err := db.Exec(`DROP DATABASE IF EXISTS "` + name + `" WITH (FORCE)`)
		return err
	}
	_, err := db.Exec("DROP DATABASE IF EXISTS `" + name + "`")
	return err
}
