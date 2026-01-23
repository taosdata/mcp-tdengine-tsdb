package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Host                   string
	User                   string
	Pass                   string
	Port                   int
	DB                     string
	DSN                    string
	SchemaOverviewFilePath string
}

func InitConfig() (*Config, error) {
	config := &Config{}
	// command line flags
	hostP := flag.String("host", "localhost", "TDengine hostname")
	userP := flag.String("user", "root", "TDengine username")
	passP := flag.String("pass", "taosdata", "TDengine password")
	portP := flag.Int("port", 6041, "TDengine port")
	dbP := flag.String("db", "", "TDengine database name")
	dsnP := flag.String("dsn", "", "TDengine DSN")
	databaseDescriptionFilePathP := flag.String("schema_overview_file", "", "Path to the database schema overview file")
	flag.Parse()

	// record which flags were explicitly set
	flagSet := make(map[string]struct{})
	flag.Visit(func(f *flag.Flag) {
		flagSet[f.Name] = struct{}{}
	})

	getStr := func(name string, ptr *string, envKey string) string {
		if _, ok := flagSet[name]; ok {
			return *ptr
		}
		if v, ok := os.LookupEnv(envKey); ok {
			if s := strings.TrimSpace(v); s != "" {
				return s
			}
		}
		return *ptr
	}

	getInt := func(name string, ptr *int, envKey string) (int, error) {
		if _, ok := flagSet[name]; ok {
			return *ptr, nil
		}
		if v, ok := os.LookupEnv(envKey); ok {
			if s := strings.TrimSpace(v); s != "" {
				i, err := strconv.Atoi(s)
				if err != nil {
					return 0, fmt.Errorf("invalid %s: %v", envKey, err)
				}
				return i, nil
			}
		}
		return *ptr, nil
	}

	config.Host = getStr("host", hostP, "TDENGINE_HOST")
	config.User = getStr("user", userP, "TDENGINE_USER")
	config.Pass = getStr("pass", passP, "TDENGINE_PASS")

	p, err := getInt("port", portP, "TDENGINE_PORT")
	if err != nil {
		return nil, err
	}
	config.Port = p

	config.DB = getStr("db", dbP, "TDENGINE_DB")
	config.DSN = getStr("dsn", dsnP, "TDENGINE_DSN")
	config.SchemaOverviewFilePath = getStr("schema_overview_file", databaseDescriptionFilePathP, "TDENGINE_SCHEMA_OVERVIEW_FILE")

	return config, nil
}
