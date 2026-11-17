package snowflake

import (
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/bwmarrin/snowflake"
)

// Each application instance must use a distinct SNOWFLAKE_NODE_ID (0–1023).
// Node zero is the default for single-instance deployments.
var node = sync.OnceValue(func() *snowflake.Node {
	var id int64
	if value := os.Getenv("SNOWFLAKE_NODE_ID"); value != "" {
		parsed, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			panic(fmt.Errorf("invalid SNOWFLAKE_NODE_ID: %w", err))
		}
		id = parsed
	}
	n, err := snowflake.NewNode(id)
	if err != nil {
		panic(fmt.Errorf("initialize snowflake: %w", err))
	}
	return n
})

// Generate returns a Snowflake ID that fits in a PostgreSQL bigint.
func Generate() uint64 { return uint64(node().Generate()) }
