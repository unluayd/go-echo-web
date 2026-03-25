// Programın çalıştırılabilir paketi; main fonksiyonu burada tanımlanır.
package main

import (
	"encoding/json" // JSON serileştirme / çözümleme
	"fmt"           // Biçimlendirilmiş metin ve yazdırma
	"io"            // G/Ç yardımcıları (ör. body okuma)
	"net/http"      // HTTP durum kodları ve cookie yapısı
	"os"            // Ortam ve standart çıktı
	"strings"       // Metin karşılaştırma ve birleştirme

	"log"  // Günlük (log) çıktısı
	"time" // Zaman ve süre (cookie süresi için)

	"github.com/joho/godotenv"               // .env dosyasından ortam değişkeni yükleme
	"github.com/labstack/echo/v4"            // Echo web framework
	"github.com/labstack/echo/v4/middleware" // Hazır middleware'ler (logger vb.)
)

// User, JSON gövdesi ve yanıtlarında kullanılan kullanıcı modelidir.
// json etiketleri, alan adlarının API'de nasıl görüneceğini belirler.
type User struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
}

// MainHandler, /main GET isteğine basit metin yanıtı döner.
func MainHandler(c echo.Context) error {
	return c.String(http.StatusOK, "Main Endpointine istek atıldı.")
}

// UsersHandler, /user/:data yolunu işler; data path parametresi, diğerleri query string'dir.
// data "string" ise düz metin, "json" ise JSON nesnesi döner; aksi halde 400.
func UsersHandler(c echo.Context) error {
	dataType := c.Param("data")          // URL'deki :data parçası (ör. json, string)
	username := c.QueryParam("username") // ?username=...
	name := c.QueryParam("name")         // ?name=...
	surname := c.QueryParam("surname")   // ?surname=...

	if strings.EqualFold(dataType, "string") {
		return c.String(http.StatusOK, fmt.Sprintf("Username: %s, Name: %s, Surname: %s", username, name, surname))
	} else if strings.EqualFold(dataType, "json") {
		return c.JSON(http.StatusOK, map[string]string{
			"username": username,
			"name":     name,
			"surname":  surname,
		})
	}
	return c.String(http.StatusBadRequest, "Invalid data type.")
}

// AddUserHandler, POST /user ile gelen JSON gövdesini User yapısına çözümler ve aynı veriyi JSON olarak geri döner.
func AddUserHandler(c echo.Context) error {
	user := User{}
	body, err := io.ReadAll(c.Request().Body) // İstek gövdesinin tamamını oku
	if err != nil {
		return c.String(http.StatusInternalServerError, "Error reading request body.")
	}
	err = json.Unmarshal(body, &user) // JSON -> struct
	if err != nil {
		return c.String(http.StatusBadRequest, "Invalid user data.")
	}

	fmt.Println(user)
	fmt.Println(user.Name)
	fmt.Println(user.Surname)
	fmt.Println(user.Username)

	return c.JSON(http.StatusOK, User{
		Username: user.Username,
		Name:     user.Name,
		Surname:  user.Surname,
	})

}

// MainAdmin, kimliği doğrulanmış admin kullanıcısı için korumalı ana admin mesajını döner.
func MainAdmin(c echo.Context) error {
	return c.String(http.StatusOK, "Admin Endpointine istek atıldı.")
}

// setHeaders, istekte Content-Type başlığının application/json olmasını zorunlu kılar (şu an devre dışı: e.Use yorum satırında).
func setHeaders(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		ct := strings.ToLower(strings.TrimSpace(c.Request().Header.Get(echo.HeaderContentType)))
		if !strings.HasPrefix(ct, "application/json") {
			return c.String(http.StatusBadRequest, "Content-Type must be application/json")
		}
		return next(c) // Koşul sağlanıyorsa sıradaki handler veya middleware'e geç
	}
}

// LoginHandler, query ile gelen kullanıcı adı ve şifreyi kontrol eder; başarılıysa oturum cookie'si yazar.
func LoginHandler(c echo.Context) error {
	username := c.QueryParam("username")
	password := c.QueryParam("password")

	if username == "admin" && password == "123" {
		cookie := http.Cookie{
			Name:     "userId",                       // Cookie adı
			Value:    "1",                            // Oturum bayrağı (örnek: giriş yapılmış kullanıcı)
			Path:     "/",                            // Cookie'nin hangi yollar için gönderileceği
			Expires:  time.Now().Add(48 * time.Hour), // Tarayıcıdaki son geçerlilik zamanı
			HttpOnly: true,                           // JavaScript ile okunamaz (XSS riskini azaltır)
			Secure:   true,                           // Yalnızca HTTPS üzerinden gönderilir
			SameSite: http.SameSiteNoneMode,          // Çapraz site isteklerinde de gönderim (Secure ile birlikte)
			MaxAge:   86400,                          // Saniye cinsinden ömür (yaklaşık 1 gün)
		}
		c.SetCookie(&cookie) // Yanıt başlığına Set-Cookie ekler
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Login successful.",
		})
	} else {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "Invalid username or password.",
		})
	}
}

// checkCookie, admin rotalarından önce çalışır; userId cookie'si yoksa veya değeri beklenen değilse 401 döner.
func checkCookie(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		cookie, err := c.Cookie("userId")
		if err != nil {
			if strings.Contains(err.Error(), "http: named cookie not present") {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"message": "Herhangi bir cookie bulunamadı.",
				})
			} else {
				return c.JSON(http.StatusInternalServerError, map[string]string{
					"message": "Internal server error.",
				})
			}
		}
		if cookie.Value == "1" {
			return next(c) // Geçerli oturum; asıl handler'a devam
		} else {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"message": "Invalid cookie.",
			})
		}
	}
}

// init, main'den önce bir kez çalışır; .env varsa ortam değişkenlerini yükler.
func init() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: .env not loaded (%v); using process environment only", err)
	} else {
		log.Println("environment variables loaded from .env")
	}
}

// main, Echo sunucusunu kurar, middleware ve route'ları bağlar, :8080'de dinlemeye başlar.
func main() {
	e := echo.New() // Yeni Echo örneği

	//	e.Use(setHeaders) // İstenirse tüm rotalara JSON Content-Type zorunluluğu (şu an kapalı)

	// Her istek için konsola method, uri ve HTTP durumunu yazar
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "method=${method}, uri=${uri}, status=${status}\n",
		Output: os.Stdout,
	},
	))

	e.GET("/main", MainHandler)

	// /admin altındaki rotalar bu grupta toplanır (ortak prefix)
	adminGroup := e.Group("/admin")

	/*
		İsteğe bağlı HTTP Basic Auth örneği (şu an yorumda):
		adminGroup.Use(middleware.BasicAuth(func(username, password string, c echo.Context) (bool, error) {
			if username == "admin" && password == "123456" {
				return true, nil
			}
			return false, nil
		}))
	*/

	// /admin/main yalnızca geçerli userId cookie'si ile erişilebilir
	adminGroup.GET("/main", MainAdmin, checkCookie)
	// /admin/login ile query parametreleri üzerinden giriş ve cookie oluşturma
	adminGroup.GET("/login", LoginHandler)

	e.GET("/user/:data", UsersHandler) // Ör. /user/json?username=...
	e.POST("/user", AddUserHandler)    // JSON body ile kullanıcı ekleme

	// Sunucuyu başlat; hata olursa loglayıp çık (Fatal)
	e.Logger.Fatal(e.Start(":8080"))
}
