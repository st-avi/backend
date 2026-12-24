package user

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
)

// incrWithTTL 將 key 的計數 +1 並回傳目前次數；window 為計算區間，自第一次計數起算
// 每次都以 NX 設定 TTL：已有 TTL 時不會延長，先前設定失敗時則會在下次計數補上
func incrWithTTL(ctx context.Context, key string, window time.Duration) (int, error) {
	n, err := g.Redis().Incr(ctx, key)
	if err != nil {
		return 0, err
	}
	if _, err = g.Redis().Expire(ctx, key, int64(window.Seconds()), gredis.ExpireOption{NX: true}); err != nil {
		return 0, err
	}
	return int(n), nil
}
