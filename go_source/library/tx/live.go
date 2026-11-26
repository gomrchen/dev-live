package tx

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"time"
)

// 推拉流域名与防盗链 Key 通过环境变量注入，禁止写死
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func pushDomain() string { return getEnv("TX_PUSH_DOMAIN", "push.example.com") }
func playDomain() string { return getEnv("TX_PLAY_DOMAIN", "play.example.com") }
func pushKey() string    { return getEnv("TX_PUSH_KEY", "change_me") }

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

// StreamName 根据房间号生成流名
func StreamName(roomId uint64) string {
	return fmt.Sprintf("room_%d", roomId)
}

// BuildURLs 生成推流地址与拉流地址（带防盗链签名）
func BuildURLs(roomId uint64) (pushURL, playURL string) {
	stream := StreamName(roomId)
	txTime := strconv.FormatInt(time.Now().Add(24*time.Hour).Unix(), 16)
	txSecret := md5Hex(pushKey() + stream + txTime)

	pushURL = fmt.Sprintf("rtmp://%s/live/%s?txSecret=%s&txTime=%s",
		pushDomain(), stream, txSecret, txTime)
	playURL = fmt.Sprintf("https://%s/live/%s.m3u8?txSecret=%s&txTime=%s",
		playDomain(), stream, txSecret, txTime)
	return
}
