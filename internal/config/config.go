package config

const ServiceLabel = "notify_service"

type Config struct {
	HTTPPort string `env:"HTTP_PORT"`
	AMQPURL  string `env:"AMQP_URL"`
	Smtp     Smtp   `env:",prefix=SMTP_"`
}

type Smtp struct {
	User     string `env:"USER"`
	Password string `env:"PASSWORD"`
}
