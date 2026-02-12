package config

import (
	"fmt"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type (
	Config struct {
		Host             string `mapstructure:"host"`
		Port             string `mapstructure:"port"`
		EnablePrintRoute bool   `mapstructure:"enable_print_route"`

		App   `mapstructure:",squash"`
		Log   `mapstructure:",squash"`
		DB    `mapstructure:",squash"`
		Redis `mapstructure:",squash"`
		JWT   `mapstructure:",squash"`
	}

	JWT struct {
		AccessSecret  string `mapstructure:"jwt_access_secret"`
		RefreshSecret string `mapstructure:"jwt_refresh_secret"`
		AccessTTL     int    `mapstructure:"jwt_access_ttl"`  // seconds, e.g. 900 (15 min)
		RefreshTTL    int    `mapstructure:"jwt_refresh_ttl"` // seconds, e.g. 604800 (7 days)
	}

	App struct {
		Env     string `mapstructure:"app_env"`
		Name    string `mapstructure:"app_name"`
		Version string `mapstructure:"app_version"`
	}

	Log struct {
		Level string `mapstructure:"log_level"`
	}

	DB struct {
		Host        string `mapstructure:"db_host"`
		Port        string `mapstructure:"db_port"`
		User        string `mapstructure:"db_user"`
		Password    string `mapstructure:"db_password"`
		Name        string `mapstructure:"db_name"`
		UseSSL      string `mapstructure:"db_use_ssl"`
		AutoMigrate bool   `mapstructure:"db_auto_migrate"`
	}

	Redis struct {
		Addr     string `mapstructure:"redis_addr"`
		Port     string `mapstructure:"redis_port"`
		Password string `mapstructure:"redis_pwd"`
	}
)

var Cfg *Config

func Init() error {
	viper.AutomaticEnv()

	var results map[string]interface{}

	viper.SetConfigFile(".env")
	if err := viper.ReadInConfig(); err != nil {
		fmt.Printf("error reading config file, %s\n", err)
	}

	err := viper.Unmarshal(&results)
	if err != nil {
		fmt.Printf("unable to decode into map, %v\n", err)
	}

	decErr := mapstructure.WeakDecode(results, &Cfg)
	if decErr != nil {
		fmt.Printf("error decode map to config, %v\n", decErr)
	}

	pflag.String("host", "", "server host")
	pflag.String("port", "8081", "server port")
	pflag.String("app_env", "dev", "app env")
	pflag.String("log_level", "info", "log level")

	pflag.Parse()
	viper.BindPFlags(pflag.CommandLine)

	Cfg = &Config{
		Host:             viper.GetString("host"),
		Port:             viper.GetString("port"),
		EnablePrintRoute: viper.GetBool("enable_print_route"),
		App: App{
			Env:     viper.GetString("app_env"),
			Name:    viper.GetString("app_name"),
			Version: viper.GetString("app_version"),
		},
		Log: Log{
			Level: viper.GetString("log_level"),
		},
		DB: DB{
			Host:        viper.GetString("db_host"),
			Port:        viper.GetString("db_port"),
			User:        viper.GetString("db_user"),
			Password:    viper.GetString("db_password"),
			Name:        viper.GetString("db_name"),
			UseSSL:      viper.GetString("db_use_ssl"),
			AutoMigrate: viper.GetBool("db_auto_migrate"),
		},
		Redis: Redis{
			Addr:     viper.GetString("redis_addr"),
			Port:     viper.GetString("redis_port"),
			Password: viper.GetString("redis_pwd"),
		},
		JWT: JWT{
			AccessSecret:  viper.GetString("jwt_access_secret"),
			RefreshSecret: viper.GetString("jwt_refresh_secret"),
			AccessTTL:     jwtTTL(viper.GetInt("jwt_access_ttl"), 900),     // default 15 min
			RefreshTTL:    jwtTTL(viper.GetInt("jwt_refresh_ttl"), 604800), // default 7 days
		},
	}

	return nil
}

func jwtTTL(val, defaultSec int) int {
	if val > 0 {
		return val
	}
	return defaultSec
}

func (db *DB) GetDSN() string {
	sslMode := "disable"
	if db.UseSSL == "true" || db.UseSSL == "required" {
		sslMode = "require"
	}
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		db.Host, db.Port, db.User, db.Password, db.Name, sslMode)
}
