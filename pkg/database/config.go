package database

type MySQLConfig struct {
	Host                  string `env:"MYSQL_HOST"`
	Port                  int    `env:"MYSQL_PORT"`
	User                  string `env:"MYSQL_USER"`
	Password              string `env:"MYSQL_PASSWORD"`
	Database              string `env:"MYSQL_DATABASE"`
	MaxOpenConnections    int    `env-default:"20"`
	MaxIdleConnections    int    `env-default:"15"`
	ConnectionMaxLifeTime int    `env-default:"60"`
}
