package csrf

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/tsingsun/woocoo/pkg/conf"
)

func TestApply(t *testing.T) {
	t.Run("empty cookie", func(t *testing.T) {
		mdl := CSRF()
		mdl.ApplyFunc(conf.NewFromStringMap(map[string]any{
			"authKey": "test",
		}))
		assert.Equal(t, "csrf", mdl.Name())
	})
	t.Run("err sameSite", func(t *testing.T) {
		mw := CSRF().(*Middleware)
		mw.ApplyFunc(conf.NewFromStringMap(map[string]any{
			"authKey": "test",
			"cookie": map[string]any{
				"name":     "test",
				"path":     "/",
				"domain":   "localhost",
				"maxAge":   3600,
				"secure":   true,
				"httpOnly": true,
				"sameSite": "2",
			},
		}))
		assert.True(t, mw.config.Cookie.Secure)
	})
	t.Run("err sameSite", func(t *testing.T) {
		assert.Panics(t, func() {
			CSRF().ApplyFunc(conf.NewFromStringMap(map[string]any{
				"authKey": "test",
				"cookie": map[string]any{
					"name":     "test",
					"path":     "/",
					"domain":   "localhost",
					"maxAge":   3600,
					"secure":   false,
					"httpOnly": true,
					"sameSite": "lax",
				},
			}))
		})
	})
}

func TestCSRF(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	w := httptest.NewRecorder()
	_, srv := gin.CreateTestContext(w)
	t.Run("empty", func(t *testing.T) {
		g := srv.Group("empty")
		g.Use(CSRF().ApplyFunc(conf.NewFromStringMap(map[string]any{
			"authKey": "test",
		})))
		g.GET("/", func(c *gin.Context) {
			c.String(200, "test")
		})
		w = httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/empty/", nil)
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)
		assert.Contains(t, w.Body.String(), "test")
		// token/cookie 模型已移除, 不再下发 cookie
		assert.Empty(t, w.Header().Get("Set-Cookie"))
		// X-CSRF-Token 响应头仍下发随机值, 兼容既有前端取头逻辑
		assert.NotEmpty(t, w.Header().Get("X-CSRF-Token"))
	})
	t.Run("fetchMetadata", func(t *testing.T) {
		srv.Use(CSRF().ApplyFunc(conf.NewFromStringMap(map[string]any{
			"authKey":        "test",
			"trustedOrigins": []string{"localhost"},
			// cookie 配置仅为兼容保留, 实际不参与校验
			"cookie": map[string]any{
				"name":     "test",
				"path":     "/",
				"domain":   "localhost",
				"maxAge":   3600,
				"secure":   false,
				"httpOnly": true,
				"sameSite": "2",
			},
		})))
		srv.GET("/fetch/", func(c *gin.Context) {
			c.String(200, "test")
		})
		srv.POST("/fetch/", func(c *gin.Context) {
			c.String(200, "upload")
		})

		r := httptest.NewRequest("GET", "/fetch/", nil)
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)
		token := w.Header().Get("X-CSRF-Token")
		assert.NotEmpty(t, token)

		// 无 Sec-Fetch-Site 且无 Origin 的请求视为非浏览器请求, 放行
		r = httptest.NewRequest("POST", "/fetch/", nil)
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)

		// 同源请求放行
		r = httptest.NewRequest("POST", "/fetch/", nil)
		r.Host = "localhost"
		r.Header.Set("Origin", "http://localhost/")
		r.Header.Set("X-CSRF-Token", token)
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)

		// 跨域请求(Sec-Fetch-Site: cross-site)被拒
		r = httptest.NewRequest("POST", "/fetch/", nil)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Origin", "http://evil.com")
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 403, w.Code)

		// 跨域 Origin 且无 Sec-Fetch-Site(旧浏览器)被拒
		r = httptest.NewRequest("POST", "/fetch/", nil)
		r.Header.Set("Origin", "http://evil.com")
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 403, w.Code)

		// trustedOrigins 中 schema-less 的 origin 按 https 前缀放行
		r = httptest.NewRequest("POST", "/fetch/", nil)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.Header.Set("Origin", "https://localhost")
		w = httptest.NewRecorder()
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)
	})
	t.Run("skip", func(t *testing.T) {
		srv.Use(CSRF().ApplyFunc(conf.NewFromStringMap(map[string]any{
			"authKey": "test",
			"exclude": []string{"/skip"},
		})))
		srv.GET("/skip", func(c *gin.Context) {
			c.String(200, "skip")
		})
		w = httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/skip", nil)
		srv.ServeHTTP(w, r)
		assert.Equal(t, 200, w.Code)
		assert.Contains(t, w.Body.String(), "skip")
	})
}
