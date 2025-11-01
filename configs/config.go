package configs

import (
	"os"
)

var (
	DB_DSN     = "root:root@tcp(127.0.0.1:3306)/miniProject?charset=utf8mb4&parseTime=True&loc=Local"
	JWT_SECRET = os.Getenv("JWT_SECRET")
	UPLOAD_DIR = os.Getenv("UPLOAD_DIR")
)
