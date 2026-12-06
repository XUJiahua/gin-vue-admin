package config

type Server struct {
	Starter Starter
	JWT     JWT
	System  System
	Captcha Captcha
	Sqlite  SchemaNaming
	Pgsql   SchemaNaming
}
type SchemaNaming struct {
	Prefix   string
	Singular bool
}
