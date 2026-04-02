package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"gaokao-zhiyuan/internal/config"

	"database/sql"
	stdmysql "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()
	cfg := config.Load()

	var (
		dir    = flag.String("dir", "migrations", "migrations目录（相对 apps/api）")
		action = flag.String("action", "up", "up|down|version|force")
		steps  = flag.Int("steps", 0, "down时回滚步数（0=全部）")
		forceV = flag.Int("forceVersion", -1, "force版本号（仅action=force）")
	)
	flag.Parse()

	dsn := cfg.MySQLDSN()
	// migrate 对 DSN 的 parseTime 等参数敏感，这里确保格式正确
	if _, err := stdmysql.ParseDSN(dsn); err != nil {
		log.Fatalf("invalid mysql dsn: %v", err)
	}

	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("open mysql: %v", err)
	}
	defer sqlDB.Close()

	driver, err := mysql.WithInstance(sqlDB, &mysql.Config{})
	if err != nil {
		log.Fatalf("migrate mysql driver: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", *dir),
		cfg.MySQL.Database,
		driver,
	)
	if err != nil {
		log.Fatalf("migrate init: %v", err)
	}

	switch *action {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("migrate up: %v", err)
		}
		log.Println("migrate up done")
	case "down":
		if *steps > 0 {
			if err := m.Steps(-*steps); err != nil && err != migrate.ErrNoChange {
				log.Fatalf("migrate down steps: %v", err)
			}
			log.Println("migrate down steps done")
			return
		}
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatalf("migrate down: %v", err)
		}
		log.Println("migrate down done")
	case "version":
		v, dirty, err := m.Version()
		if err == migrate.ErrNilVersion {
			fmt.Println("version: nil")
			return
		}
		if err != nil {
			log.Fatalf("migrate version: %v", err)
		}
		fmt.Printf("version: %d (dirty=%v)\n", v, dirty)
	case "force":
		if *forceV < 0 {
			fmt.Fprintln(os.Stderr, "forceVersion 必须 >= 0")
			os.Exit(2)
		}
		if err := m.Force(*forceV); err != nil {
			log.Fatalf("migrate force: %v", err)
		}
		log.Println("migrate force done")
	default:
		fmt.Fprintln(os.Stderr, "未知 action：", *action)
		os.Exit(2)
	}
}
