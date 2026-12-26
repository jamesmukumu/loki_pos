package services

import (
	"strconv"

	"github.com/bwmarrin/snowflake"
	"go.laravel.com/config"
)

func newSnowflake(env *config.Env) *snowflake.Node {
	defaultNode, _ := snowflake.NewNode(1)
	return env.Value("SNOWFLAKE_NODE_ID", defaultNode, func(value string) (*snowflake.Node, error) {
		nodeID, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return nil, err
		}
		return snowflake.NewNode(nodeID)
	})
}
