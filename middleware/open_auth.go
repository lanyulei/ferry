package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	jwt "ferry/pkg/jwtauth"
	"ferry/pkg/logger"
	"ferry/pkg/redis"
	"ferry/tools"
	"ferry/tools/config"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// OpenAuth API认证中间件
func OpenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求中获取认证参数 - 使用更合适的命名
		appKey := c.Request.Header.Get("X-App-Key")
		signature := c.Request.Header.Get("X-Signature")
		timestampStr := c.Request.Header.Get("X-Timestamp")
		nonce := c.Request.Header.Get("X-Nonce")

		// 2. 验证参数是否完整
		if appKey == "" || signature == "" || timestampStr == "" || nonce == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "缺少必要的认证参数",
			})
			c.Abort()
			return
		}

		// 3. 验证时间戳是否有效
		timestamp, err := strconv.ParseInt(timestampStr, 10, 64)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的时间戳格式",
			})
			c.Abort()
			return
		}

		currentTime := time.Now().Unix()
		if currentTime-timestamp > config.OpenAuthConfig.Timeout || timestamp-currentTime > config.OpenAuthConfig.Timeout {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "时间戳已过期或无效",
			})
			c.Abort()
			return
		}

		// 4. 验证nonce是否已被使用
		exists, err := checkNonce(nonce)
		if err != nil {
			logger.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "验证nonce失败",
			})
			c.Abort()
			return
		}

		if exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "nonce已被使用",
			})
			c.Abort()
			return
		}

		// 记录nonce到Redis，设置过期时间
		expireTime := time.Duration(config.OpenAuthConfig.NonceExpireTime) * time.Second
		err = setNonce(nonce, expireTime)
		if err != nil {
			logger.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "存储nonce失败",
			})
			c.Abort()
			return
		}

		// 5. 从配置中获取AppSecret
		appConfig, exists := config.OpenAuthConfig.Clients[appKey]
		if !exists || appConfig == nil || appConfig.Secret == "" || appConfig.IdentityKey == 0 || appConfig.RoleKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的AppKey",
			})
			c.Abort()
			return
		}

		// 6. 验证签名是否正确
		validSign, err := generateSign(appKey, appConfig.Secret, timestampStr, nonce, c)
		if err != nil {
			logger.Error(err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 500,
				"msg":  "生成签名失败",
			})
			c.Abort()
			return
		}

		if signature != validSign {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": 401,
				"msg":  "无效的签名",
			})
			c.Abort()
			return
		}
		//设置用户ID
		claims := jwt.MapClaims{
			jwt.IdentityKey: float64(appConfig.IdentityKey),
			jwt.RoleKey:     appConfig.RoleKey,
		}
		c.Set("JWT_PAYLOAD", claims)
		// 认证通过，继续处理请求
		c.Next()
	}
}

// 签名算法：HMAC-SHA256(AppSecret, AppKey + timestamp + nonce + requestBody)
func generateSign(appKey, appSecret, timestamp, nonce string, c *gin.Context) (string, error) {
	// 获取请求体
	body, err := tools.GetBodyString2(c)
	if err != nil {
		return "", err
	}

	// 组合签名字符串
	// 按照字典序排序参数
	params := []string{appKey, timestamp, nonce, body}
	//sort.Strings(params)
	signStr := strings.Join(params, "")

	// 使用HMAC-SHA256算法生成签名
	hmacHash := hmac.New(sha256.New, []byte(appSecret))
	_, err = hmacHash.Write([]byte(signStr))
	if err != nil {
		return "", err
	}

	// 将签名转换为十六进制字符串
	signature := hex.EncodeToString(hmacHash.Sum(nil))

	return signature, nil
}

// setNonce 将nonce存储到Redis中
func setNonce(nonce string, expireTime time.Duration) error {
	key := "workorder:openauth:nonce:" + nonce
	return redis.GetClient().Set(key, time.Now().Unix(), expireTime).Err()
}

// checkNonce 检查nonce是否已存在
func checkNonce(nonce string) (bool, error) {
	key := "workorder:openauth:nonce:" + nonce
	exists, err := redis.GetClient().Exists(key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}
