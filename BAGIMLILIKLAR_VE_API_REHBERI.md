# Bağımlılıklar ve API rehberi

Bu belge, **hiç Go veya Echo bilmeyen** birinin; bu projede hangi **kütüphanelerin** neden kullanıldığını, **hangi fonksiyon/metodların** ne iş yaptığını, **parametre ve dönüş değerlerini** ve kodda **nerede bir araya geldiklerini** öğrenmesi için yazılmıştır. Örnekler, mümkün olduğunca bu repodaki `main.go` ile uyumludur.

---

## 0. Temel kavramlar (sıfırdan)

### Modül ve bağımlılık

- **Go modülü**: Projenin `go.mod` dosyasında tanımlanan isimdir (`module golang-echo-101`). Başka projeler bu kodu `import` ile çekmez; bu bir **uygulama** (çalıştırılabilir `main` paketi).
- **Bağımlılık (dependency)**: Kodunuzun `import` ile kullandığı dış paketler. `go mod tidy` / `go build` sırasında indirilir; sürümler `go.mod` ve `go.sum` ile kilitlenir.
- **Doğrudan bağımlılık**: Sizin `import` ettiğiniz paket (ör. `github.com/labstack/echo/v4`).
- **Dolaylı (indirect) bağımlılık**: Echo gibi bir kütüphanenin kendi içinde kullandığı paketler; siz doğrudan import etmeyebilirsiniz ama derleme için gerekir.

### Bu projenin mimarisi (tek cümle)

Tek bir `main.go` dosyasında: **başlangıçta** `.env` yüklenir, **Echo** HTTP sunucusu kurulur, **middleware** (log) ve **route**’lar tanımlanır; gelen her istekte Echo ilgili **handler** fonksiyonunu çağırır.

---

## 1. `go.mod`’de görünen paketler (harita)

| Paket | Sizin kullanımınız | Rolü |
|--------|-------------------|------|
| `github.com/labstack/echo/v4` | Doğrudan | Web framework: routing, context, middleware. |
| `github.com/labstack/echo/v4/middleware` | Doğrudan | Hazır middleware (logger). |
| `github.com/joho/godotenv` | Doğrudan (kodda) | `.env` dosyasını okuyup ortam değişkeni yapar. |
| `github.com/labstack/gommon`, `fasttemplate`, `bytebufferpool` | Dolaylı | Echo’nun log/format gibi iç işleri. |
| `github.com/mattn/go-isatty`, `go-colorable` | Dolaylı | Terminal renk / TTY kontrolü (log çıktısı). |
| `golang.org/x/net`, `x/crypto`, `x/sys`, `x/text`, `x/time` | Dolaylı | Ağ, şifreleme, sistem, metin, rate limiter vb. Echo alt bağımlılıkları. |

Aşağıda önce **Go standart kütüphanesi**, sonra **Echo**, sonra **godotenv** anlatılır.

---

## 2. Go standart kütüphanesi (`import` ile gelir, `go get` gerekmez)

### 2.1 `encoding/json`

**Ne işe yarar?** Go değerleri ile JSON metni arasında dönüşüm.

| Fonksiyon | Bu projede kullanım | Parametreler | Dönüş |
|-----------|---------------------|--------------|--------|
| `json.Unmarshal(data []byte, v any) error` | `AddUserHandler` içinde gövdeyi `User` struct’ına çözer. | `data`: ham JSON byte’ları; `v`: doldurulacak struct’un **pointer**’ı (`&user`). | Hata yoksa `nil`; JSON bozuksa `error`. |

**Projede kod:**

```go
err = json.Unmarshal(body, &user)
```

**Kim kullanır?** `AddUserHandler`. Okunan HTTP gövdesi (`[]byte`) → bellekteki `User` yapısı.

**İlgili (dolaylı):** `c.JSON` Echo tarafında struct/map’i JSON yanıta çevirir; bu standart `json.Marshal` benzeri işi framework içinde yapar.

---

### 2.2 `fmt`

**Ne işe yarar?** Biçimlendirilmiş yazdırma ve string üretme.

| Fonksiyon | Bu projede kullanım | Parametreler | Dönüş |
|-----------|---------------------|--------------|--------|
| `fmt.Sprintf(format string, a ...any) string` | `UsersHandler`’da tek satırlık metin yanıtı üretmek için. | Biçim dizgisi + değişkenler (`%s` vb.). | Yeni `string`. |
| `fmt.Println(a ...any) (n int, err error)` | `AddUserHandler`’da kullanıcıyı konsola yazmak için. | Yazdırılacak değerler. | Yazılan bayt sayısı ve olası hata. |

**Örnek:**

```go
return c.String(http.StatusOK, fmt.Sprintf("Username: %s, Name: %s, Surname: %s", username, name, surname))
```

---

### 2.3 `io`

**Ne işe yarar?** Genel okuma/yazma arayüzleri.

| Fonksiyon | Bu projede kullanım | Parametreler | Dönüş |
|-----------|---------------------|--------------|--------|
| `io.ReadAll(r io.Reader) ([]byte, error)` | İstek gövdesini baştan sona okur. | `r`: `c.Request().Body` (`io.Reader`). | Tüm byte’lar veya hata. |

**Projede:**

```go
body, err := io.ReadAll(c.Request().Body)
```

**Dikkat:** `Body` bir kez okunur; tekrar okumak için kopyalamak gerekir. Bu handler’da tek okuma var.

---

### 2.4 `net/http`

**Ne işe yarar?** HTTP protokolü, durum kodları, `Cookie` tipi, `Request`, `ResponseWriter` (Echo bunları Context arkasında kullanır).

| Sabit / tip | Bu projede kullanım |
|-------------|---------------------|
| `http.StatusOK`, `StatusBadRequest`, `StatusUnauthorized`, `StatusInternalServerError` | Yanıt durum kodu olarak `c.String` / `c.JSON` ile. |
| `http.Cookie` yapısı | `LoginHandler`’da `SetCookie` öncesi alanları doldurmak için. |
| `http.SameSiteNoneMode` | Cookie `SameSite` alanı. |

**`http.Cookie` alanları (projede doldurulan):**

- `Name`, `Value`: tarayıcıda saklanan anahtar/değer.
- `Path`: hangi URL yollarında cookie gönderilir.
- `Expires`: mutlak son kullanma zamanı (`time.Time`).
- `MaxAge`: saniye cinsinden ömür.
- `HttpOnly`, `Secure`, `SameSite`: güvenlik ve gönderim kuralları.

---

### 2.5 `os`

**Ne işe yarar?** İşletim sistemi ile etkileşim.

| Kullanım | Bu projede |
|----------|------------|
| `os.Stdout` | Logger middleware’in log çıktısını standart çıktıya yazması için `middleware.LoggerWithConfig` içinde `Output: os.Stdout`. |

---

### 2.6 `strings`

**Ne işe yarar?** String işlemleri.

| Fonksiyon | Bu projede | Parametreler | Dönüş |
|-----------|------------|--------------|--------|
| `strings.EqualFold(s, t string) bool` | Path parametresinin `string` / `json` olup olmadığını büyük-küçük harf duyarsız kontrol. | İki string. | Eşleşme bool. |
| `strings.ToLower(s string) string` | `setHeaders` içinde Content-Type karşılaştırması. | String. | Küçük harfli kopya. |
| `strings.TrimSpace(s string) string` | Baştaki/sondaki boşlukları atma. | String. | Kırpılmış string. |
| `strings.HasPrefix(s, prefix string) bool` | `application/json` önek kontrolü. | String, önek. | bool. |
| `strings.Contains(s, substr string) bool` | Cookie hata mesajında “cookie yok” ayırt etmek için. | String, alt string. | bool. |

---

### 2.7 `log`

**Ne işe yarar?** Basit günlük; varsayılan olarak stderr’e yazar.

| Fonksiyon | Bu projede | Parametreler | Dönüş |
|-----------|------------|--------------|--------|
| `log.Printf(format string, v ...any)` | `.env` yüklenemeyince uyarı. | Biçim + değerler. | Yok. |
| `log.Println(v ...any)` | `.env` başarıyla yüklendiğinde bilgi. | Değerler. | Yok. |

---

### 2.8 `time`

**Ne işe yarar?** Anlık zaman ve süre.

| API | Bu projede | Açıklama |
|-----|------------|----------|
| `time.Now() time.Time` | Şu anki zaman. | |
| `time.Hour` | Sabit süre (1 saat). | |
| `t.Add(d Duration) Time` | Cookie `Expires` için `time.Now().Add(48 * time.Hour)`. | |

---

## 3. `github.com/labstack/echo/v4` — ana framework

### 3.1 Echo nedir?

**HTTP sunucusu** ve **router** (yönlendirici) sağlar: gelen isteğin yoluna ve metoduna göre bir **handler** fonksiyonunu çalıştırır. Her istek için bir **`echo.Context`** (`c`) verir; handler’lar `func(c echo.Context) error` imzasına uyar.

### 3.2 `echo.New() *Echo`

| | |
|--|--|
| **Parametre** | Yok. |
| **Dönüş** | Yeni `*Echo` örneği (boş route tablosu, varsayılan ayarlar). |
| **Projede** | `main` içinde `e := echo.New()`. |

---

### 3.3 `(*Echo).Use(middleware ...MiddlewareFunc)`

| | |
|--|--|
| **Ne yapar?** | **Global middleware** ekler; sonra tanımlanan tüm route’lar bu zincirden geçer. |
| **Parametre** | Bir veya daha fazla `MiddlewareFunc` (`func(HandlerFunc) HandlerFunc`). |
| **Dönüş** | Yok. |

**Projede:** `middleware.LoggerWithConfig(...)` buraya verilir.

---

### 3.4 `(*Echo).GET(path string, h HandlerFunc, m ...MiddlewareFunc)`

| | |
|--|--|
| **Ne yapar?** | `GET` metodu için route kaydeder. |
| **path** | Ör. `"/main"`, `"/user/:data"` (`:data` = isimli parametre). |
| **h** | İstek eşleşince çağrılacak handler. |
| **m** | İsteğe bağlı; sadece bu route için ek middleware. |
| **Dönüş** | `*Route` (çoğu örnekte kullanılmaz). |

**Projede örnekler:**

- `e.GET("/main", MainHandler)`
- `e.GET("/user/:data", UsersHandler)`
- `adminGroup.GET("/main", MainAdmin, checkCookie)` — burada `checkCookie` route’a özel middleware.

---

### 3.5 `(*Echo).POST(path string, h HandlerFunc, m ...MiddlewareFunc)`

`GET` ile aynı mantık; **HTTP POST** için.

**Projede:** `e.POST("/user", AddUserHandler)`.

---

### 3.6 `(*Echo).Group(prefix string, m ...MiddlewareFunc) *Group`

| | |
|--|--|
| **Ne yapar?** | Ortak URL öneki ve isteğe bağlı grup middleware’i ile alt route’lar tanımlamayı kolaylaştırır. |
| **prefix** | Ör. `"/admin"` → grup içi `GET("/login", ...)` aslında `/admin/login` olur. |
| **Dönüş** | `*Group`; üzerinde `GET`, `POST`, `Use` vb. çağrılır. |

**Projede:** `adminGroup := e.Group("/admin")`.

---

### 3.7 `(*Echo).Start(address string) error`

| | |
|--|--|
| **Ne yapar?** | TCP sunucusunu açar ve bloklayarak istekleri dinler. |
| **address** | Ör. `":8080"` (tüm arayüzler), `"127.0.0.1:8080"` (yalnızca localhost). |
| **Dönüş** | Sunucu normal kapanırsa `nil`; hata (port meşgul vb.) `error`. |

**Projede:** `e.Logger.Fatal(e.Start(":8080"))` — hata olursa log + program çıkışı.

---

### 3.8 `echo.HandlerFunc` ve `echo.MiddlewareFunc`

```go
type HandlerFunc func(c Context) error
type MiddlewareFunc func(next HandlerFunc) HandlerFunc
```

- **HandlerFunc**: Bir isteğin son işleyicisi (JSON dönmek gibi).
- **MiddlewareFunc**: İçine `next` alır; önce/sonra iş yapıp `next(c)` ile devam eder veya erken `return` ile zinciri keser.

**Projede:** `MainHandler`, `checkCookie`, `setHeaders` bu tiplere uyar.

---

### 3.9 `echo.Context` — projede kullanılan metodlar

`c` ile gelen başlıca API’ler:

| Metod | Parametre / kullanım | Dönüş | Bu projede ne için? |
|--------|----------------------|--------|----------------------|
| `c.Param(name string) string` | Route’taki `:name` | String | `UsersHandler`: `data`. |
| `c.QueryParam(name string) string` | `?name=değer` | String | Kullanıcı adı, şifre, filtre alanları. |
| `c.Request() *http.Request` | — | Standart Go isteği | `Body`, `Header` okumak için. |
| `c.String(code int, s string) error` | HTTP kodu, metin gövde | `error` | Düz metin yanıt. |
| `c.JSON(code int, i any) error` | HTTP kodu, struct/map | `error` | JSON yanıt. |
| `c.SetCookie(cookie *http.Cookie)` | Cookie pointer | `error` | Giriş sonrası `Set-Cookie` başlığı. |
| `c.Cookie(name string) (*http.Cookie, error)` | Cookie adı | Cookie veya hata | `checkCookie` içinde `userId` okuma. |

---

### 3.10 `echo.HeaderContentType`

`Content-Type` başlığının standart adı için sabit string. **Projede:** `c.Request().Header.Get(echo.HeaderContentType)`.

---

### 3.11 `(*Echo).Logger`

Echo’nun iç logger’ı. **Projede:** `e.Logger.Fatal(...)` — ölümcül log + `os.Exit`.

---

## 4. `github.com/labstack/echo/v4/middleware`

### 4.1 `middleware.LoggerWithConfig(config LoggerConfig) MiddlewareFunc`

| | |
|--|--|
| **Ne yapar?** | Her istek için (çoğunlukla yanıt gittikten sonra) tek satır log üretir. |
| **LoggerConfig** | `Format`: şablon (`${method}`, `${uri}`, `${status}` …); `Output`: `io.Writer` (projede `os.Stdout`). |
| **Dönüş** | `MiddlewareFunc` — `e.Use(...)` ile eklenir. |

**Projede:**

```go
e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
    Format: "method=${method}, uri=${uri}, status=${status}\n",
    Output: os.Stdout,
}))
```

**Kim kullanır?** Sadece `main`; tüm başarılı eşleşen istekler bu logdan geçer.

### 4.2 Yorumdaki `middleware.BasicAuth`

Kodda kapalı; açılırsa `Authorization: Basic ...` başlığını doğrulayan middleware eklenirdi. İmza: doğrulayıcı fonksiyon `(username, password string, c echo.Context) (bool, error)` döner.

---

## 5. `github.com/joho/godotenv`

### 5.1 `godotenv.Load(filenames ...string) error`

| | |
|--|--|
| **Ne yapar?** | Varsayılan olarak çalışma dizinindeki `.env` dosyasını okur; `KEY=value` satırlarını süreç ortamına yükler (`os.Getenv` ile görünür olur). |
| **Parametre** | Boş bırakılırsa `.env`; istenirse dosya yolu verilebilir. |
| **Dönüş** | Dosya yoksa / okunamazsa `error` (projede Fatal yok, sadece log). |

**Projede:** `init()` içinde bir kez çağrılır.

**Not:** Şu anki handler’lar `DB_*` ortam değişkenlerini okumuyor; yükleme ilerideki veritabanı kodu için hazırlık niteliğinde.

---

## 6. Projede “kim ne kullanıyor?” — özet tablo

| Dosya / fonksiyon | Kullandığı paket / API |
|-------------------|-------------------------|
| `init` | `godotenv.Load`, `log.Printf`, `log.Println` |
| `main` | `echo.New`, `e.Use`, `middleware.LoggerWithConfig`, `e.GET`, `e.POST`, `e.Group`, `e.Logger.Fatal`, `e.Start`, `os.Stdout` |
| `MainHandler` | `c.String`, `http.StatusOK` |
| `UsersHandler` | `c.Param`, `c.QueryParam`, `strings.EqualFold`, `fmt.Sprintf`, `c.String`, `c.JSON`, `http.StatusOK` / `StatusBadRequest` |
| `AddUserHandler` | `io.ReadAll`, `c.Request().Body`, `json.Unmarshal`, `fmt.Println`, `c.JSON`, `http.Status*` |
| `MainAdmin` | `c.String`, `http.StatusOK` |
| `setHeaders` | `c.Request().Header.Get`, `echo.HeaderContentType`, `strings.ToLower`, `TrimSpace`, `HasPrefix`, `c.String`, `next(c)` |
| `LoginHandler` | `c.QueryParam`, `http.Cookie`, `time.Now().Add`, `c.SetCookie`, `c.JSON` |
| `checkCookie` | `c.Cookie`, `strings.Contains`, `c.JSON`, `next(c)` |

---

## 7. Uçtan uca minik örnek (zihin modeli)

**Senaryo:** Tarayıcı `GET /user/json?username=a&name=b&surname=c` atıyor.

1. **Ağ:** İstek 8080 portuna gelir.
2. **Echo:** Metot `GET`, yol `/user/json` → `UsersHandler` eşleşir.
3. **Middleware:** Önce `Logger` çalışır; sonunda status loglanır.
4. **Handler:** `c.Param("data")` → `"json"`; query parametreleri okunur; `c.JSON(200, map...)` ile gövde üretilir.
5. **Standart kütüphane:** Echo içinde JSON encode (marshal) yapılır; HTTP yanıtı yazılır.

---

## 8. İleride okumak için

- Resmi Echo dokümantasyonu: [https://echo.labstack.com/](https://echo.labstack.com/)
- Go `net/http` ve `encoding/json`: [https://pkg.go.dev/net/http](https://pkg.go.dev/net/http), [https://pkg.go.dev/encoding/json](https://pkg.go.dev/encoding/json)
- godotenv: [https://github.com/joho/godotenv](https://github.com/joho/godotenv)

---

*Bu belge, yazıldığı tarihteki `main.go` ve `go.mod` ile uyumludur; bağımlılık sürümleri veya kod değişince güncellenmelidir.*
