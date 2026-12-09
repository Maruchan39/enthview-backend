package database

type MySQLConfig struct {
	Host                  string `env:"MYSQL_HOST" env-required:"true"`
	Port                  int    `env:"MYSQL_PORT" env-required:"true"`
	User                  string `env:"MYSQL_USER" env-required:"true"`
	Password              string `env:"MYSQL_PASSWORD"`
	Database              string `env:"MYSQL_DATABASE" env-required:"true"`
	MaxOpenConnections    int    `env-default:"20"`
	MaxIdleConnections    int    `env-default:"15"`
	ConnectionMaxLifeTime int    `env-default:"60"`
}
