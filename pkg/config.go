package pkg

import (
	"log/slog"
	"os"
)

func GetConnectionString() string {

	data, err := os.LookupEnv("DATABASE_URL")

	if !err {
		slog.Error("Cant get database url")
	}

	return data
}
