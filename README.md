# 🤖 Berxwedan Telegram Bot - Groq AI

Profesyonel Telegram botu **Go** ile yazılmış, **Groq AI** entegrasyonu ile.

## 🌟 Özellikler

✅ **Türkçe/Kürtçe Tam Destek**
- Komutlar Kürtçe: `/destpeke`, `/alîkarî`, `/ai`
- Hoşgeldin ve cevaplar Kürtçe
- Groq AI'ı Kürtçe/Türkçe kullanabilir

✅ **Groq AI Entegrasyonu**
- Hızlı ve profesyonel cevaplar
- Multilingual destek
- Max 500 token output

✅ **Çoklu Grup Desteği**
- Özel sohbetlerde çalışır
- Grup sohbetlerinde çalışır
- Rate limiting hazır

✅ **Railway Ready**
- Docker optimized
- Environment variables
- Otomatik restart

## 📋 Komutlar

| Komut | Açıklama | Mînak |
|-------|----------|-------|
| `/destpeke` | Botu tanı | `/destpeke` |
| `/alîkarî` | Yardım | `/alîkarî` |
| `/ai [soru]` | Groq AI'dan cevap sor | `/ai Kurê çi ye?` |

## 🚀 Kurulum

### Gereksinimler
- Go 1.21+
- Telegram Bot Token (BotFather'dan)
- Groq API Key (console.groq.com'dan)

### Yerel Çalıştırma

```bash
# 1. Repoyu klonla
git clone https://github.com/AmedKalesi/Berxwedan.git
cd Berxwedan

# 2. Bağımlılıkları yükle
go mod download

# 3. .env dosyası oluştur
cp .env.example .env

# 4. .env dosyasını düzenle (Token ve API Key ekle)
nano .env

# 5. Çalıştır
go run main.go groq.go config.go
```

### Railway'e Deploy

1. **GitHub'a Push Et**
   ```bash
   git add .
   git commit -m "Initial commit"
   git push origin main
   ```

2. **Railway.app'e Bağlan**
   - https://railway.app gidin
   - GitHub repo'sunu bağlayın
   - Aşağıdaki variables ekleyin:
     - `TELEGRAM_BOT_TOKEN`: Token buraya
     - `GROQ_API_KEY`: API Key buraya

3. **Deploy Et**
   - "Deploy" butonuna basın
   - Bot otomatik başlayacak

## 📝 Proje Yapısı

```
Berxwedan/
├── main.go              # Ana bot dosyası
├── groq.go              # Groq AI istemcisi
├── config.go            # Mesajlar & konfigürasyon
├── go.mod               # Go modülü
├── Dockerfile           # Docker build
├── railway.json         # Railway konfigürasyonu
├── .env.example         # Örnek .env
└── README.md            # Bu dosya
```

## 🔐 Güvenlik

- **API Keys**: `.env` dosyasında tutulur (Git'e push edilmez)
- **Input Validation**: Gelen mesajlar kontrol edilir
- **Rate Limiting**: Hazır yapı (Groq'un kendi limitleri)

## 🛠️ Geliştirilecek Özellikler

- [ ] Veritabanı (SQL/MongoDB)
- [ ] Komut kategorileri
- [ ] Kullanıcı istatistikleri
- [ ] Webhook vs Polling seçeneği
- [ ] Admin komutları
- [ ] Hata loglama sistemi

## 📞 Destek

Sorularınız için:
- GitHub Issues açın
- Bot'a `/ai` ile sorun

## 📄 Lisans

MIT License - Özgürce kullanın

## 🎯 Yapılı Teknolojiler

- **Go 1.21** - Hızlı ve profesyonel
- **Telegram Bot API** - Official SDK
- **Groq AI** - En hızlı LLM inference
- **Railway** - Cloud deployment
- **Docker** - Container

---

**Yapan**: [AmedKalesi](https://github.com/AmedKalesi)
**Sürüm**: 1.0.0
**Tarih**: 2026-05-05
