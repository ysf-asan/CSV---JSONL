# 🦋 datamorph

**datamorph** hızlı, güvenilir ve production-ready bir veri dönüştürme aracıdır. JSONL ve CSV formatları arasında sorunsuz dönüşüm yapar, iç içe JSON yapılarını akıllıca düzleştirir ve otomatik tip çıkarımı yapar.

## ✨ Özellikler

### 🚀 Yüksek Performans
- **Paralel işleme** ile maksimum hız
- Goroutine'ler, channel'lar ve WaitGroup ile optimize edilmiş mimari
- Büyük dosyalarda (50K+ satır) saniyeler içinde dönüşüm

### 🧠 Akıllı Şema Keşfi
- **İki aşamalı (two-pass) yaklaşım**: Önce tüm JSON nesnelerini tarar, sonra tam şemayı çıkarır
- Dinamik şema desteği: Her JSON nesnesinin farklı alanlara sahip olması sorun değil
- Hiçbir veri kaybı olmaz

### 📐 İç İçe JSON Düzleştirme
- İç içe JSON nesnelerini otomatik olarak düzleştirir
- `{"user": {"name": "Ali"}}` → `user_name` şeklinde CSV sütununa dönüşür
- Derin iç içe yapılar desteklenir

### 🔍 Otomatik Tip Çıkarımı
- CSV'den JSONL'ye dönüşümde akıllı tip algılama
- String değerleri otomatik olarak `int`, `float`, `bool` veya `string` olarak dönüştürür
- "100" → `100` (sayı), "true" → `true` (boolean)

### 🛡️ Güvenilir Hata Yönetimi
- Tüm dosya işlemleri için kapsamlı hata kontrolü
- Kullanıcı dostu hata mesajları
- Geçersiz JSON satırları atlanır, işlem devam eder

## 📦 Kurulum

### Derleme

Go 1.16 veya üzeri gereklidir.

```bash
go build -o datamorph.exe main.go
```

Windows'ta `datamorph.exe`, Linux/Mac'te `datamorph` olarak derleyebilirsiniz.

## 🎯 Kullanım

### Temel Kullanım

```bash
# JSONL'den CSV'ye dönüştürme
datamorph input.jsonl output.csv

# CSV'den JSONL'ye dönüşüm
datamorph input.csv output.jsonl
```

Araç dosya uzantılarına göre otomatik olarak dönüşüm yönünü belirler:
- `.jsonl` → `.csv`: JSONL'den CSV'ye
- `.csv` → `.jsonl`: CSV'den JSONL'ye

### Örnek JSONL Dosyası

```jsonl
{"id": 1, "name": "Ali", "age": 25, "active": true, "user": {"email": "ali@example.com", "address": {"city": "Istanbul"}}}
{"id": 2, "name": "Ayşe", "age": 30, "active": false, "user": {"email": "ayse@example.com"}}
```

Bu dosya CSV'ye dönüştürüldüğünde:

```csv
active,age,id,name,user_address_city,user_email
true,25,1,Ali,Istanbul,ali@example.com
false,30,2,Ayşe,,ayse@example.com
```

### Örnek CSV Dosyası

```csv
id,name,age,active,score
1,Ali,25,true,95.5
2,Ayşe,30,false,88.0
```

Bu dosya JSONL'ye dönüştürüldüğünde:

```jsonl
{"active":true,"age":25,"id":1,"name":"Ali","score":95.5}
{"active":false,"age":30,"id":2,"name":"Ayşe","score":88.0}
```

## 🏗️ Mimari

### JSONL → CSV Dönüşüm Süreci

1. **Şema Keşfi (Discovery)**: Tüm JSONL dosyası taranarak benzersiz tüm anahtarlar bulunur
2. **Düzleştirme (Flattening)**: İç içe JSON nesneleri `parent_child` formatına dönüştürülür
3. **Paralel İşleme**:
   - **Reader goroutine**: Dosyayı satır satır okur
   - **Worker goroutines** (4 adet): JSON parse ve düzleştirme işlemlerini paralel yapar
   - **Writer goroutine**: CSV formatına dönüştürüp dosyaya yazar

### CSV → JSONL Dönüşüm Süreci

1. **Header Okuma**: CSV'nin ilk satırı başlık olarak okunur
2. **Tip Çıkarımı**: Her değer `autoParseType` fonksiyonuyla uygun tipe dönüştürülür
3. **Paralel İşleme**:
   - **Reader goroutine**: CSV satırlarını okur
   - **Worker goroutines** (4 adet): CSV satırlarını map'e dönüştürür ve tip çıkarımı yapar
   - **Writer goroutine**: JSONL formatına dönüştürüp dosyaya yazar

## 📊 Performans

- **10.000 satır**: <1 saniye
- **50.000 satır**: ~0.5-0.6 saniye
- **Büyük dosyalar**: Paralel işleme sayesinde hızlı ve verimli

## 🔧 Teknik Detaylar

- **Dil**: Go (Golang)
- **Bağımlılıklar**: Sadece standart kütüphane (no external dependencies)
- **Concurrency**: Goroutines, Channels, sync.WaitGroup
- **Dosya Formatları**: JSONL (JSON Lines), CSV (RFC 4180 uyumlu)

## ⚠️ Notlar

- JSONL dosyasında geçersiz JSON satırları sessizce atlanır
- CSV'de eksik sütunlar boş string olarak işlenir
- Dizi (array) değerleri JSON string olarak CSV'ye yazılır
- CSV başlık sırası alfabetik olarak sıralanır

## 📝 Lisans

Bu proje açık kaynak kodludur ve istediğiniz gibi kullanabilirsiniz.

## 🤝 Katkıda Bulunma

Önerileriniz ve geri bildirimleriniz için issue açabilirsiniz!

---

**datamorph** ile veri dönüşümleriniz artık çok daha hızlı ve sorunsuz! 🚀
