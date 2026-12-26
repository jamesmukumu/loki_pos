package services

import (
	"context"

	"github.com/bwmarrin/snowflake"
	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Snowflake *snowflake.Node
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{Snowflake: newSnowflake(env)}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
