package services

import (
	"sync"
	"testing"

	"go.laravel.com/config"
)

func TestSnowflakeNodeConfiguration(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  int64
	}{
		{"", 1},
		{"0", 0},
		{"42", 42},
		{"1023", 1023},
	} {
		t.Run(tc.value, func(t *testing.T) {
			env := config.NewEnv(map[string]string{"SNOWFLAKE_NODE_ID": tc.value})
			svc := New(env, nil)
			if err := env.Err(); err != nil {
				t.Fatal(err)
			}
			if got := svc.Snowflake.Generate().Node(); got != tc.want {
				t.Fatalf("node = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSnowflakeRejectsInvalidNodeConfiguration(t *testing.T) {
	for _, value := range []string{"-1", "1024", "invalid"} {
		t.Run(value, func(t *testing.T) {
			env := config.NewEnv(map[string]string{"SNOWFLAKE_NODE_ID": value})
			New(env, nil)
			if env.Err() == nil {
				t.Fatal("expected invalid node configuration to be reported")
			}
		})
	}
}

func TestSnowflakeServiceGeneratesUniqueIDsConcurrently(t *testing.T) {
	svc := New(config.NewEnv(nil), nil)
	ids := make(chan int64, 1000)
	var workers sync.WaitGroup
	for range 10 {
		workers.Go(func() {
			for range 100 {
				ids <- svc.Snowflake.Generate().Int64()
			}
		})
	}
	workers.Wait()
	close(ids)

	seen := make(map[int64]bool)
	for id := range ids {
		if id <= 0 || seen[id] {
			t.Fatalf("invalid or duplicate ID: %d", id)
		}
		seen[id] = true
	}
}
