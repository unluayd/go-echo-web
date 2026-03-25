# Program çalışırken veri akışı

Bu belge, `golang-echo-101` uygulaması başladığında ve bir HTTP isteği geldiğinde verinin ve kontrolün nasıl aktığını adım adım anlatır. Önce kısa bir **terimler sözlüğü** var; metinde geçen yabancı/teknik sözcükler orada da toplanmıştır.

---

## Terimler sözlüğü (jargon)

| Terim | Açıklama |
|--------|-----------|
| **HTTP isteği (request)** | İstemci (tarayıcı, Postman, başka bir program) sunucuya gönderdiği mesaj: metot (GET, POST), yol (`/main`), isteğe bağlı başlıklar (headers), isteğe bağlı gövde (body). |
| **HTTP yanıtı (response)** | Sunucunun istemciye döndüğü mesaj: durum kodu (200, 401, …), başlıklar, gövde (metin veya JSON). |
| **Route (rota)** | “Şu URL desenine ve şu HTTP metoduna gelince şu fonksiyonu çalıştır” kuralı. Örnek: `GET /main` → `MainHandler`. |
| **Handler** | Bir rotaya bağlı, isteği işleyen Go fonksiyonu. Echo’da imza: `func(c echo.Context) error`. |
| **Middleware** | Handler’dan önce (ve bazen sonra) zincire giren fonksiyon; log, kimlik doğrulama, ortak kontroller burada yapılır. Zincirde `next(c)` ile sıradaki adıma geçilir. |
| **Echo Context (`c`)** | Tek bir istek–yanıt döngüsü için Echo’nun verdiği nesne; URL parametreleri, query, cookie, yanıt yazma (`c.JSON`, `c.String`) buradan yapılır. |
| **Path parametresi** | URL yolunun parçası olarak tanımlanan değişken. Örnek: rota `/user/:data` ve istek `/user/json` ise `data` = `json`. |
| **Query string (sorgu dizisi)** | URL’de `?` sonrası: `?username=a&name=b`. Echo’da `c.QueryParam("username")` ile okunur. |
| **JSON marshal / unmarshal** | Go struct ↔ JSON metni dönüşümü. `json.Unmarshal`: JSON → struct; `c.JSON`: struct/map → JSON yanıtı. |
| **Durum kodu (status code)** | Yanıtın anlamını özetleyen sayı: 200 OK, 400 Bad Request, 401 Unauthorized, 500 Internal Server Error. |
| **Cookie** | Sunucunun `Set-Cookie` başlığı ile tarayıcıya bıraktığı küçük veri; sonraki isteklerde tarayıcı aynı site için `Cookie` başlığında geri gönderir. |
| **Group** | Echo’da ortak yol öneki (`/admin`) ve ortak middleware’leri bir arada toplamak için kullanılan yapı. |
| **Dinleme (listen)** | İşletim sistemi üzerinde bir **port** (ör. 8080) açıp gelen TCP bağlantılarını kabul etme. |
| **Port** | Aynı makinede birden çok ağ programını ayırt etmek için kullanılan numara; bu uygulama `:8080` üzerinde dinler. |
| **.env / ortam değişkeni** | Çalışma ortanına özel ayarlar (veritabanı adresi vb.); `godotenv` proje kökündeki `.env` dosyasını okuyup süreç ortamına yükler. |
| **XSS (Cross-Site Scripting)** | Kötü niyetli script’in başka kullanıcının tarayıcısında çalışması riski; `HttpOnly` cookie’ler bu script’lerden okunamaz. |

---

## Bölüm 1: Program henüz istek almadan önce

### 1.1 Süreç başlangıcı

`go run .` veya derlenmiş ikili çalıştırıldığında işletim sistemi yeni bir **süreç (process)** başlatır. Go çalışma ortamı paketleri yükler, sonra özel başlatma sırasını uygular.

### 1.2 `init()` — paket yüklendikten sonra, `main()` öncesi

`main.go` içindeki `init` fonksiyonu **tam olarak bir kez** çalışır; sıra `main`’den öncedir.

1. `godotenv.Load()` çağrılır.
2. Çalışma dizininde `.env` varsa dosya okunur; içindeki `ANAHTAR=değer` satırları **ortam değişkeni** gibi sürece işlenir (sonradan `os.Getenv` ile okunabilir).
3. Dosya yoksa veya okunamazsa program **durmaz**; log’a uyarı yazılır, mevcut ortam değişkenleri kullanılır.

Bu aşamada henüz ağ dinlenmez; sadece yapılandırma yüklemesi yapılır.

### 1.3 `main()` — Echo ve rota tablosu

1. `echo.New()` ile yeni bir Echo **örneği** oluşturulur (yönlendirici + middleware zinciri + HTTP sunucu ayarları).
2. `e.Use(middleware.LoggerWithConfig(...))` ile **global middleware** eklenir: bundan sonra kayıtlı **her** istek önce bu logger’dan geçer.
3. Rotalar tanımlanır (`e.GET`, `e.POST`, `adminGroup.GET`, …). Bu adımda henüz istek yok; sadece “eşleştirme tablosu” doldurulur.
4. `e.Start(":8080")` çağrılır:
   - İşletim sisteminden 8080 portu üzerinde dinleme istenir.
   - Başarılıysa program **bloklanır** ve gelen bağlantıları kabul etmeye hazır hale gelir (olay döngüsü / goroutine’ler ile istekler işlenir).

`e.Logger.Fatal(...)` ile sarılmış olduğu için dinleme hatasında (ör. port meşgul) süreç log yazar ve çıkar.

---

## Bölüm 2: Tek bir HTTP isteğinin genel yolu

Aşağıdaki sıra tipik bir istek için geçerlidir (Echo’nun iç yapısı özetlenmiştir).

1. **TCP**: İstemci `localhost:8080`’e bağlanır; HTTP mesajı bu bağlantı üzerinden gelir.
2. **HTTP ayrıştırma**: Go’nun `net/http` katmanı isteği metot, yol, başlıklar ve gövdeye böler.
3. **Echo yönlendirme**: Yol ve metot, kayıtlı **route**’larla eşleştirilir; eşleşen **handler** ve o seviyedeki **middleware** listesi belirlenir.
4. **Middleware zinciri**: Global `Logger` önce çalışır; istek ilgili gruptaki ve rotadaki middleware’lerden geçer. Bir middleware `next(c)` demezse zincir kesilir ve sonraki handler çalışmaz.
5. **Handler**: Asıl iş mantığı çalışır; `c.String`, `c.JSON` vb. ile yanıt hazırlanır.
6. **Geri dönüş**: Middleware’ler (varsa “sonra” aşaması) tamamlanır; logger durum kodunu yazar.
7. **Yanıt gönderimi**: HTTP yanıtı istemciye TCP üzerinden gider.

---

## Bölüm 3: Rota bazlı ayrıntılı akış

### 3.1 `GET /main` → `MainHandler`

| Adım | Ne olur? |
|------|-----------|
| 1 | Logger middleware isteği kayda geçirir (method, uri). |
| 2 | Rota eşleşir; ekstra middleware yok. |
| 3 | `MainHandler` çalışır. |
| 4 | `c.String(200, "...")` ile gövde düz metin, durum 200 OK olur. |
| 5 | Logger yanıt durumunu (200) loglar. |

**Veri:** İstemciden gövde beklenmez; path/query kullanılmaz.

---

### 3.2 `GET /user/:data` → `UsersHandler`

Örnek: `/user/json?username=u&name=n&surname=s`

| Adım | Ne olur? |
|------|-----------|
| 1 | Logger çalışır. |
| 2 | `data` path parametresi ayrıştırılır (`json`). |
| 3 | Query parametreleri okunur (`username`, `name`, `surname`). |
| 4 | `data` büyük/küçük harf duyarsız `string` ise tek bir metin satırı üretilir ve 200 döner. |
| 5 | `json` ise alanlar bir `map` içine konur; `c.JSON` ile JSON gövde ve 200 döner. |
| 6 | İkisi de değilse 400 Bad Request ve hata metni. |

**Veri akışı:** URL → path + query → Go string/map → yanıt gövdesi (metin veya JSON).

---

### 3.3 `POST /user` → `AddUserHandler`

| Adım | Ne olur? |
|------|-----------|
| 1 | Logger çalışır. |
| 2 | `io.ReadAll(c.Request().Body)` ile ham gövde (byte dizisi) okunur. |
| 3 | `json.Unmarshal` ile gövde `User` struct’ına dönüştürülür; JSON geçersizse 400. |
| 4 | Okuma hatasında 500. |
| 5 | Başarıda alanlar konsola yazılır; `c.JSON` ile aynı kullanıcı yapısı JSON olarak 200 ile döner. |

**Veri akışı:** Ham HTTP gövdesi (JSON metni) → `User` (bellekteki yapı) → tekrar JSON yanıt.

---

### 3.4 `GET /admin/login` → `LoginHandler`

Örnek: `/admin/login?username=admin&password=123`

| Adım | Ne olur? |
|------|-----------|
| 1 | Logger çalışır. |
| 2 | Query’den `username` ve `password` okunur. |
| 3 | Sabit kontrol: `admin` / `123` ise cookie nesnesi oluşturulur (`userId=1`, süre, `HttpOnly`, `Secure`, `SameSite` ayarları). |
| 4 | `c.SetCookie` yanıta `Set-Cookie` başlığını ekler; istemci (tarayıcı) cookie’yi saklar. |
| 5 | JSON gövde: `{"message":"Login successful."}` ve 200. |
| 6 | Kimlik bilgisi yanlışsa 401 ve hata mesajı; cookie set edilmez. |

**Önemli:** `Secure: true` cookie’yi yalnızca **HTTPS** bağlantılarında güvenilir şekilde gönderilir; düz **HTTP** ile testte cookie davranışı tarayıcıya göre değişebilir veya set edilmeyebilir.

---

### 3.5 `GET /admin/main` → `checkCookie` + `MainAdmin`

Bu rota **route seviyesinde** `checkCookie` middleware’i ile kayıtlıdır; sıra önemlidir: önce `checkCookie`, sonra `MainAdmin`.

| Adım | Ne olur? |
|------|-----------|
| 1 | Global Logger çalışır. |
| 2 | `checkCookie` içinde `c.Cookie("userId")` ile istek başlıklarından cookie okunmaya çalışılır. |
| 3 | Cookie yoksa hata mesajında `named cookie not present` aranır; varsa 401 + Türkçe “cookie bulunamadı” JSON’u; zincir **biter**, `MainAdmin` **çalışmaz**. |
| 4 | Başka bir okuma hatasında 500 JSON. |
| 5 | Cookie var ama değer `1` değilse 401 “Invalid cookie.”; yine `MainAdmin` çalışmaz. |
| 6 | Değer `1` ise `next(c)` çağrılır → `MainAdmin` çalışır → 200 ve admin metni. |

**Veri akışı:** İstemci isteğinde `Cookie: userId=1` başlığı (tarayıcı otomatik ekler) → middleware doğrulama → handler yanıtı.

---

## Bölüm 4: Şu an devre dışı olan parçalar

- **`setHeaders`**: `e.Use(setHeaders)` yorum satırında. Açılırsa her istekte `Content-Type: application/json` zorunluluğu **isteğin** başlığında aranır; aksi halde 400.
- **Basic Auth** bloğu: Yorumda; açılırsa `/admin` grubuna kullanıcı adı/şifre ile HTTP Basic kimlik doğrulama eklenirdi (Authorization başlığı).

---

## Bölüm 5: Özet şema (metinsel)

```
[İstemci] --HTTP request--> [:8080 dinleyen Echo]
                                |
                                v
                         [Logger middleware]
                                |
              +-----------------+------------------+
              |                                    |
    (route eşleşmesi)                    (404 vb. yoksa)
              |
              v
    [Grup / rota middleware] (ör. checkCookie)
              |
              v
         [Handler] --> c.JSON / c.String / Set-Cookie
              |
              v
         [HTTP response] --> [İstemci]
```

---

## Bölüm 6: Bu projede `.env` ve veri akışı

`init` içinde `.env` yüklenir; **mevcut `main.go` akışında** handler’lar doğrudan `DB_HOST` vb. okumuyor. Yani şu anki istek yolu için veri akışı **veritabanına bağlanmaz**; `.env` ileride eklenecek kod için ortamı hazırlar.

---

*Bu dosya, depodaki `main.go` ile uyumlu olacak şekilde yazılmıştır; rota veya middleware değişirse belgeyi güncellemek gerekir.*
