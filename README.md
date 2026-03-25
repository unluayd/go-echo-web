# golang-echo-101

[Echo v4](https://echo.labstack.com/) ile yazılmış küçük bir Go HTTP API örneği: basit rotalar, JSON/metin yanıtları, cookie tabanlı admin koruması ve `.env` ile ortam yükleme.

## Gereksinimler

- [Go](https://go.dev/dl/) 1.26 veya uyumlu sürüm

## Çalıştırma

```bash
cd golang-echo-101
go mod download
go run .
```

Sunucu varsayılan olarak **http://127.0.0.1:8080** adresinde dinler.

Proje kökünde `.env` dosyası varsa `init` aşamasında yüklenir; dosya yoksa uygulama yine çalışır (yalnızca uyarı loglanır). Örnek için `.env.example` dosyasına bakın.

## API özeti

| Metot | Yol | Açıklama |
|--------|-----|----------|
| GET | `/main` | Basit metin yanıtı |
| GET | `/user/:data` | `data`: `json` veya `string` (büyük/küçük harf duyarsız). Query: `username`, `name`, `surname` |
| POST | `/user` | Gövde: JSON (`username`, `name`, `surname`); aynı alanlarla JSON döner |
| GET | `/admin/login` | Query: `username=admin`, `password=123` → başarılıysa `userId` cookie set edilir |
| GET | `/admin/main` | Geçerli `userId=1` cookie olmadan **401** |

**Örnek:**

```bash
curl "http://localhost:8080/user/json?username=u&name=n&surname=s"
curl -X POST http://localhost:8080/user -H "Content-Type: application/json" -d '{"username":"a","name":"b","surname":"c"}'
```

**Not:** `LoginHandler` içinde cookie `Secure: true` tanımlıdır; düz HTTP ile yerel testte tarayıcı cookie’yi set etmeyebilir. Gerekirse geliştirme ortamında `Secure: false` kullanın.

## Dokümantasyon

- [VERI_AKISI.md](./VERI_AKISI.md) — İstek/yanıt ve program akışı
- [BAGIMLILIKLAR_VE_API_REHBERI.md](./BAGIMLILIKLAR_VE_API_REHBERI.md) — Kütüphaneler, metodlar ve parametreler

## Lisans

Belirtilmemiştir; kişisel / eğitim amaçlı kullanım için örnek kod niteliğindedir.
