# 🚀 Sentinel-AI: Intelligent API Gateway & Security Shield

**Sentinel-AI** is a high-performance, transparent API Gateway built in **Go**. It goes beyond traditional proxying by integrating **Google Gemini AI** to provide real-time error diagnostics and a built-in **Brute-Force security layer**.

## 🌟 Key Features
- **Transparent Reverse Proxy:** Seamlessly routes all paths and query parameters to your backend.
- **AI-Powered Diagnostics:** Uses the official Google GenAI SDK (Gemini 2.5-Flash) to analyze 4xx/5xx errors and provide fix suggestions.
- **Security Hardening:** Detects and alerts on potential Brute-Force attacks (401/403 tracking) with a thread-safe mutex logic.
- **Intelligent Filtering:** Automatically ignores non-critical errors (like 505) to reduce notification fatigue.
- **Persistence:** Logs every incident, AI analysis, and status code into a local SQLite database for auditing.
- **Professional Notifications:** Sends personalized HTML diagnostic reports via SMTP with proper headers.

## 🛠️ Tech Stack
- **Language:** Go (Golang)
- **AI Engine:** Google GenAI SDK
- **Database:** SQLite (Pure-Go driver)
- **Monitoring:** Real-time Reverse Proxy & SMTP

## 🚀 Quick Start
1. **Clone & Install Dependencies:**
   `
   go get google.golang.org/genai
   go get modernc.org/sqlite
`
2. **Configure:** Update \`GeminiKey\`, \`SenderEmail\`, and \`AppPassword\` in \`main.go\`.
3. **Run:**
   `bash
   go run main.go
   `

## 🧠 Diagnostic Flow
1. **Intercept:** Sentinel-AI catches any response >= 400.
2. **Analyze:** If it's a server error, the raw log is sent to Gemini AI with an SRE-focused prompt.
3. **Notify:** An alert is triggered for the engineering team with a root-cause analysis.
4. **Archive:** The entire event is stored in \`sentinel.db\`.

**Sentinel-AI**, Go diliyle geliştirilmiş, yüksek performanslı ve şeffaf bir API Gateway çözümüdür. Sadece trafiği yönlendirmekle kalmaz, **Google Gemini AI** entegrasyonu sayesinde hataları gerçek zamanlı analiz eder ve dahili **Brute-Force koruması** sağlar.

## 🌟 Öne Çıkan Özellikler
- **Şeffaf Ters Vekil Sunucu (Reverse Proxy):** Tüm dizinleri ve parametreleri asıl API'nize hiçbir bozulma olmadan iletir.
- **AI Destekli Teşhis:** Gemini 2.5-Flash SDK kullanarak 4xx/5xx hatalarını analiz eder ve çözüm önerileri sunar.
- **Güvenlik Katmanı:** Ardışık 401/403 hatalarını takip ederek olası Brute-Force saldırılarını tespit eder ve uyarır.
- **Akıllı Filtreleme:** 505 gibi kritik olmayan hataları ayıklayarak bildirim kirliliğini önler.
- **Denetim Günlüğü (Audit Log):** Tüm olayları, AI analizlerini ve hata kodlarını SQLite üzerinde arşivler.
- **SMTP Bildirimleri:** Mühendislik ekibine kişiselleştirilmiş, HTML formatında teşhis raporları gönderir.

## 🛠️ Teknoloji Yığını
- **Dil:** Go (Golang)
- **Yapay Zeka:** Google GenAI SDK
- **Veritabanı:** SQLite
- **İletişim:** SMTP & Transparent Proxy

## 🚀 Kurulum
1. **Paketleri İndir:**
   `
   go get google.golang.org/genai
   go get modernc.org/sqlite
   `
2. **Yapılandır:** \`main.go\` içerisindeki API anahtarını ve SMTP bilgilerini güncelleyin.
3. **Çalıştır:**
   `
   go run main.go`
