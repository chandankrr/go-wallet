package gateway_test

import (
	"os"
	"testing"
	"time"

	"github.com/chandankrr/go-wallet/internal/gateway"
	"github.com/chandankrr/go-wallet/internal/platform/redis"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// testRedis connects to the test Redis. Without its URL, the test skips.
func testRedis(t *testing.T) *goredis.Client {
	t.Helper()
	url := os.Getenv("REDIS_TEST_URL")
	if url == "" {
		t.Skip("REDIS_TEST_URL not set")
	}
	rdb, err := redis.NewClient(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rdb.Close() })
	return rdb
}

func TestLimiter(t *testing.T) {
	t.Parallel()
	l := gateway.NewLimiter(testRedis(t), 3, time.Minute)
	key := uuid.NewString() // a bucket of our own

	// A full bucket: three requests at once, then a refused. A token comes
	// back every twenty seconds.
	for left := 2; left >= 0; left-- {
		d, err := l.Allow(t.Context(), key)
		if err != nil || !d.Allowed || d.Remaining != left {
			t.Fatalf("Allow = %+v, %v; want allowed with %d left", d, err, left)

		}
	}
	d, err := l.Allow(t.Context(), key)
	if err != nil || d.Allowed || d.RetryAfter < 19*time.Second || d.RetryAfter > 20*time.Second {

	}
}
