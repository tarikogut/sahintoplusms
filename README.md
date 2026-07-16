# TopluSMS - Toplu SMS Yönetim Platformu

> Kurumsal SMS gönderim platformu. Hiyerarşik hesap yapısı ile Ana Bayi → Bayi → Müşteri zincirinde kredi yönetimi, toplu SMS gönderimi ve raporlama.

🔗 **Canlı:** https://toplusms.link  
📦 **Repo:** https://github.com/tarikogut/sahintoplusms

---

## Ekran Görüntüleri

| Özellik | Açıklama |
|---|---|
| Kontrol Paneli | Bakiye, gönderim istatistikleri, son aktiviteler |
| SMS Gönderimi | Tekli, toplu, zamanlanmış SMS gönderimi |
| Hesap Yönetimi | ANA BAYI → BAYI → MUSTERI hiyerarşisi |
| Kredi Yönetimi | Kredi yükleme, transfer, bakiye takibi |
| Kullanıcı Yönetimi | Kullanıcı oluşturma, rol atama, admin impersonation |
| Telefon Rehberi | Kişi ve grup yönetimi |
| Raporlar | SMS raporları, teslimat durumları |

---

## Teknoloji Yığını

### Backend
- **Dil:** Go 1.22+
- **Framework:** Gin
- **ORM:** GORM
- **Veritabanı:** PostgreSQL 16
- **Cache:** Redis
- **Auth:** JWT (Access + Refresh Token), 2FA (TOTP)
- **Log:** Zap

### Frontend
- **Framework:** React 19 + TypeScript
- **Build:** Vite
- **Stil:** TailwindCSS + shadcn/ui
- **State:** Zustand
- **Veri:** TanStack Query (React Query)
- **Form:** React Hook Form + Zod
- **Routing:** React Router v6

### Altyapı
- **Sunucu:** Ubuntu 24.04 (37.27.134.97)
- **SSL:** Let's Encrypt (Nginx reverse proxy)
- **Servis:** systemd

---

## Proje Yapısı

```
sahintoplusms/
├── backend/
│   ├── cmd/server/main.go          # Uygulama giriş noktası, seed data
│   ├── internal/
│   │   ├── config/                  # Yapılandırma (env-based)
│   │   ├── middleware/              # Auth, CORS middleware
│   │   ├── models/                  # GORM modelleri
│   │   ├── modules/
│   │   │   ├── auth/               # Giriş, JWT, 2FA, şifre sıfırlama
│   │   │   ├── accounts/           # Hesap CRUD, hiyerarşi
│   │   │   ├── users/              # Kullanıcı CRUD, rol yönetimi
│   │   │   ├── wallet/             # Bakiye, transfer, kredi yükleme
│   │   │   ├── sms/                # SMS gönderim, toplu, zamanlanmış
│   │   │   ├── phonebook/          # Kişi ve grup yönetimi
│   │   │   ├── templates/          # SMS şablonları
│   │   │   ├── senderids/          # Başlık yönetimi
│   │   │   ├── providers/          # SMS sağlayıcı adaptörleri
│   │   │   ├── smsroutes/          # SMS yönlendirme
│   │   │   ├── pricing/            # Fiyatlandırma planları
│   │   │   ├── reports/            # Raporlama
│   │   │   ├── auditlogs/          # Audit log
│   │   │   ├── notifications/      # Bildirimler
│   │   │   ├── apikeys/            # API anahtarı yönetimi
│   │   │   └── settings/           # Sistem ayarları
│   │   └── pkg/
│   │       ├── database/           # PostgreSQL + Redis bağlantısı
│   │       ├── errors/             # Hata tipleri
│   │       ├── logger/             # Zap logger
│   │       └── response/           # Standart API response
│   └── go.mod
│
├── frontend/
│   ├── src/
│   │   ├── app/router.tsx          # Yeni router (lazy-loaded)
│   │   ├── App.tsx                 # Aktif router
│   │   ├── components/
│   │   │   ├── layout/             # Sidebar, Navbar, DashboardLayout
│   │   │   ├── shared/             # DataTable, PageHeader, ConfirmDialog
│   │   │   └── ui/                 # shadcn/ui bileşenleri
│   │   ├── pages/
│   │   │   ├── auth/               # Login, ForgotPassword, ResetPassword
│   │   │   ├── dashboard/          # Dashboard
│   │   │   ├── accounts/           # BayiList, MusteriList, AccountDetail
│   │   │   ├── users/              # Kullanıcı yönetimi
│   │   │   ├── sms/                # SMS gönderim, toplu, geçmiş
│   │   │   ├── phonebook/          # Kişi ve grup yönetimi
│   │   │   ├── templates/          # SMS şablonları
│   │   │   ├── senderids/          # Başlık yönetimi
│   │   │   ├── wallet/             # Bakiye ve transfer
│   │   │   ├── reports/            # Raporlar
│   │   │   ├── apikeys/            # API anahtarı
│   │   │   ├── settings/           # Ayarlar
│   │   │   └── profile/            # Profil
│   │   ├── services/               # API servis katmanı
│   │   ├── store/                  # Zustand store'ları
│   │   ├── hooks/                  # Custom hook'lar
│   │   ├── types/                  # TypeScript tipleri
│   │   └── lib/                    # Yardımcı fonksiyonlar
│   ├── package.json
│   └── vite.config.ts
│
└── .gitignore
```

---

## Hesap Hiyerarşisi

```
ANA BAYI (TopluSMS)
├── BAYI (Bayi Demo)
│   └── MUSTERI (Müşteri Demo)
├── BAYI (Istanbul Bayi)
│   ├── MUSTERI (E-Ticaret Ltd)
│   └── MUSTERI (Medya Group)
└── BAYI (Ankara Bayi)
    └── MUSTERI (Danışmanlık A.Ş.)
```

- **ANA BAYI:** Tüm hesapları yönetir, kredi yükler, alt bayiler oluşturur
- **BAYI:** Kendi müşterilerini yönetir, kredi transfer eder
- **MUSTERI:** SMS gönderir, bakiyesini görüntüler

---

## Demo Hesaplar

Tüm şifreler: `admin123`

| Kullanıcı | E-posta | Rol | Hesap |
|---|---|---|---|
| `admin` | admin@toplusms.com | ADMIN | TopluSMS (ANA BAYI) |
| `bayi` | bayi@toplusms.com | BAYI | Bayi Demo |
| `istanbul` | istanbul@toplusms.com | BAYI | Istanbul Bayi |
| `ankara` | ankara@toplusms.com | BAYI | Ankara Bayi |
| `musteri` | musteri@toplusms.com | MUSTERI | Müşteri Demo |
| `eticaret` | eticaret@toplusms.com | MUSTERI | E-Ticaret Ltd |
| `danismanlik` | danismanlik@toplusms.com | MUSTERI | Danışmanlık |
| `medya` | medya@toplusms.com | MUSTERI | Medya Group |

---

## API Endpoints

### Auth
| Method | Endpoint | Açıklama |
|---|---|---|
| POST | `/api/v1/auth/login` | Giriş (email/telefon/kullanıcı adı) |
| POST | `/api/v1/auth/refresh` | Token yenileme |
| POST | `/api/v1/auth/forgot-password` | Şifre sıfırlama isteği |
| POST | `/api/v1/auth/reset-password` | Şifre sıfırlama |
| POST | `/api/v1/auth/act-as` | Admin giriş-as (impersonation) |

### Accounts
| Method | Endpoint | Açıklama |
|---|---|---|
| GET | `/api/v1/accounts` | Hesap listesi (sayfalama, filtre) |
| POST | `/api/v1/accounts` | Hesap oluştur |
| GET | `/api/v1/accounts/:id` | Hesap detayı |
| PUT | `/api/v1/accounts/:id` | Hesap güncelle |
| DELETE | `/api/v1/accounts/:id` | Hesap sil |

### Users
| Method | Endpoint | Açıklama |
|---|---|---|
| GET | `/api/v1/users` | Kullanıcı listesi |
| POST | `/api/v1/users` | Kullanıcı oluştur (account_id destekli) |
| GET | `/api/v1/users/:id` | Kullanıcı detayı |
| PUT | `/api/v1/users/:id` | Kullanıcı güncelle |
| DELETE | `/api/v1/users/:id` | Kullanıcı sil |
| PUT | `/api/v1/users/:id/role` | Rol ata |

### Wallet
| Method | Endpoint | Açıklama |
|---|---|---|
| GET | `/api/v1/wallet` | Bakiye görüntüleme |
| POST | `/api/v1/wallet/topup` | Kredi yükleme |
| POST | `/api/v1/wallet/transfer` | Kredi transferi (ebeveyn → çocuk) |
| GET | `/api/v1/wallet/transactions` | İşlem geçmişi |
| GET | `/api/v1/wallet/transactions/:id` | İşlem detayı |

### SMS
| Method | Endpoint | Açıklama |
|---|---|---|
| POST | `/api/v1/sms/send` | Tekli SMS gönder |
| POST | `/api/v1/sms/bulk` | Toplu SMS gönder |
| GET | `/api/v1/sms` | SMS listesi |
| GET | `/api/v1/sms/:id` | SMS detayı |
| POST | `/api/v1/sms/:id/retry` | SMS yeniden gönder |

---

## Kurulum

### Backend

```bash
cd backend

# Bağımlılıklar
go mod download

# Çalıştırma
DB_HOST=localhost DB_PORT=5432 DB_USER=sahiuser DB_PASSWORD=sahipass DB_NAME=sahintoplusms \
REDIS_HOST=localhost REDIS_PORT=6379 \
JWT_SECRET=your-secret-key go run cmd/server/main.go
```

### Frontend

```bash
cd frontend

# Bağımlılıklar
npm install

# Geliştirme
npm run dev

# Production build
npm run build
```

### Deployment

```bash
# Backend (Linux amd64)
GOOS=linux GOARCH=amd64 go build -o server ./cmd/server/

# Frontend
npm run build

# Sunucuya kopyala
scp server root@37.27.134.97:/opt/toplusms/backend/bin/
scp -r dist/* root@37.27.134.97:/opt/toplusms/frontend-dist/

# Servisi yeniden başlat
ssh root@37.27.134.97 "systemctl restart toplusms"
```

---

## Ortam Değişkenleri

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `SERVER_PORT` | 8080 | Backend portu |
| `SERVER_MODE` | debug | Gin modu (debug/release) |
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | sahiuser | PostgreSQL kullanıcı |
| `DB_PASSWORD` | sahipass | PostgreSQL şifre |
| `DB_NAME` | sahintoplusms | Veritabanı adı |
| `REDIS_HOST` | localhost | Redis host |
| `REDIS_PORT` | 6379 | Redis port |
| `JWT_SECRET` | - | JWT imza anahtarı |
| `JWT_REFRESH_SECRET` | - | JWT refresh anahtarı |
| `JWT_ACCESS_EXPIRY` | 15 | Access token süre (dakika) |
| `JWT_REFRESH_EXPIRY` | 10080 | Refresh token süre (dakika) |
| `SMS_PROVIDER` | mock | SMS sağlayıcı |
| `SMS_MOCK_MODE` | true | Mock SMS modu |
| `LOG_LEVEL` | info | Log seviyesi |

---

## Veritabanı Modelleri

| Model | Açıklama |
|---|---|
| `accounts` | Hesaplar (hiyerarşik yapı) |
| `users` | Kullanıcılar |
| `wallets` | Cüzdanlar (SMS + RED SMS bakiyesi) |
| `wallet_transactions` | Kredi işlemleri |
| `sms_messages` | SMS mesajları |
| `sms_batches` | Toplu SMS partileri |
| `sms_templates` | SMS şablonları |
| `sender_ids` | SMS başlıkları |
| `providers` | SMS sağlayıcıları |
| `sms_routes` | SMS yönlendirme kuralları |
| `pricing_plans` | Fiyatlandırma planları |
| `contacts` | Rehber kişileri |
| `contact_groups` | Rehber grupları |
| `api_keys` | API anahtarları |
| `audit_logs` | Audit kayıtları |
| `notifications` | Bildirimler |
| `settings` | Sistem ayarları |

---

## Lisans

MIT
