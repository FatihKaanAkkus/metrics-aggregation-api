package config

type ClickHouseConfig struct {
	Addr string
	DB   string
	User string
	Pass string
}

type AppConfig struct {
	RedisAddr  string
	ClickHouse ClickHouseConfig
}
