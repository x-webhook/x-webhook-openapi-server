package di

import (
	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

func ProvideRedis(v *viper.Viper) *redis.Client {
	v.SetDefault("redis_address", "localhost:6379")
	v.SetDefault("redis_db", 0)

	address := v.GetString("redis_address")
	db := v.GetInt("redis_db")

	return redis.NewClient(
		&redis.Options{
			Addr: address,
			DB:   db,
		})
}
