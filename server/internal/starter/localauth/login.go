package localauth

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mojocn/base64Captcha"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"sync"
	"time"
)

type CaptchaConfig struct{ Threshold, TTLSeconds, Length, Width, Height int }
type attempt struct {
	count   int
	expires time.Time
}

// Register exposes only password login and captcha. Accounts are provisioned offline.
func (s *Service) Register(group *gin.RouterGroup, cfg CaptchaConfig) {
	store := base64Captcha.NewMemoryStore(10240, 5*time.Minute)
	var mu sync.Mutex
	attempts := map[string]attempt{}
	count := func(ip string, increment bool) int {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		for k, v := range attempts {
			if now.After(v.expires) {
				delete(attempts, k)
			}
		}
		a, ok := attempts[ip]
		if !ok {
			a = attempt{count: 1, expires: now.Add(time.Duration(cfg.TTLSeconds) * time.Second)}
		}
		if increment {
			a.count++
		}
		attempts[ip] = a
		return a.count
	}
	group.Use(func(c *gin.Context) { c.Header("Cache-Control", "no-store"); c.Next() })
	group.POST("/captcha", func(c *gin.Context) {
		n := count(c.ClientIP(), false)
		cp := base64Captcha.NewCaptcha(base64Captcha.NewDriverDigit(cfg.Height, cfg.Width, cfg.Length, 0.7, 80), store)
		id, img, _, err := cp.Generate()
		if err != nil {
			c.JSON(503, gin.H{"code": 503, "msg": "验证码暂不可用"})
			return
		}
		c.JSON(200, gin.H{"code": 0, "data": gin.H{"captchaId": id, "picPath": img, "captchaLength": cfg.Length, "openCaptcha": cfg.Threshold == 0 || n > cfg.Threshold}})
	})
	group.POST("/login", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
		var input struct {
			Username    string `json:"username"`
			Password    string `json:"password"`
			Captcha     string `json:"captcha"`
			CaptchaID   string `json:"captchaId"`
			OpenCaptcha bool   `json:"openCaptcha"`
		}
		fail := func() {
			count(c.ClientIP(), true)
			c.JSON(200, gin.H{"code": 7, "msg": "用户名、密码或验证码无效"})
		}
		if c.ShouldBindJSON(&input) != nil || len(input.Username) < 5 || len(input.Password) < 6 {
			fail()
			return
		}
		if n := count(c.ClientIP(), false); (cfg.Threshold == 0 || n > cfg.Threshold) && !store.Verify(input.CaptchaID, input.Captcha, true) {
			fail()
			return
		}
		var users []struct {
			ID                           uint
			UUID                         string
			Username, Password, NickName string
			Enable                       int
		}
		if err := s.db.WithContext(c.Request.Context()).Table("sys_users").Select("id,uuid,username,password,nick_name,enable").Where("username = ? AND deleted_at IS NULL", input.Username).Limit(2).Find(&users).Error; err != nil {
			c.JSON(503, gin.H{"code": 503, "msg": "登录暂不可用"})
			return
		}
		if len(users) != 1 || users[0].Enable != 1 {
			fail()
			return
		}
		u := users[0]
		var provisions []struct{ Mode string }
		if err := s.db.WithContext(c.Request.Context()).Table("starter_account_provisions").Select("mode").Where("user_id = ?", u.ID).Find(&provisions).Error; err != nil {
			c.JSON(503, gin.H{"code": 503, "msg": "账号凭据策略不可用"})
			return
		}
		if len(provisions) > 1 || (len(provisions) == 1 && provisions[0].Mode != "local-password") || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(input.Password)) != nil {
			fail()
			return
		}
		uid, err := uuid.Parse(u.UUID)
		if err != nil || uid == uuid.Nil {
			fail()
			return
		}
		var duplicates int64
		if s.db.WithContext(c.Request.Context()).Table("sys_users").Where("uuid = ? AND deleted_at IS NULL", u.UUID).Count(&duplicates).Error != nil || duplicates != 1 {
			fail()
			return
		}
		token, err := s.Issue(u.ID, uid, u.Username, u.NickName)
		if err != nil {
			c.JSON(503, gin.H{"code": 503, "msg": "登录暂不可用"})
			return
		}
		c.JSON(200, gin.H{"code": 0, "data": gin.H{"token": token, "expiresAt": time.Now().Add(time.Hour).UnixMilli(), "user": gin.H{"uuid": u.UUID, "userName": u.Username, "nickName": u.NickName}}})
	})
}
