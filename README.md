# Web Scraper (Go)

Bu proje, Go dili kullanılarak geliştirilmiş basit bir web scraping ve otomasyon aracıdır.  
Amaç; verilen bir URL üzerinden:

- Sayfanın ekran görüntüsünü almak
- HTML içeriğini kaydetmek
- Site içindeki linkleri çıkarmak

işlemlerini otomatik olarak gerçekleştirmektir.

---

## 🚀 Kullanılan Teknolojiler

- **Go (Golang)**
- **chromedp**
  - JavaScript ile render edilen sayfalar için
  - Headless Chrome üzerinden ekran görüntüsü alma
- **colly**
  - HTML içeriğini çekmek
  - Sayfa içindeki linkleri toplamak

---

## ⚙️ Çalışma Mantığı

1. Program çalıştırılırken hedef URL parametre olarak alınır.
2. `chromedp` kullanılarak:
   - Sayfa headless modda açılır
   - Tam ekran görüntüsü alınır
3. `colly` kullanılarak:
   - HTML içeriği çekilir
   - Aynı domaine ait linkler filtrelenir
4. Elde edilen veriler dosyalara yazılır.

---

## 📁 Üretilen Dosyalar

Program çalıştırıldığında aşağıdaki dosyalar oluşturulur:

- `screenshot.png` → Sayfanın ekran görüntüsü
- `output.txt` → HTML içeriği
- `linkler.txt` → Sitede bulunan linkler

> Bu dosyalar `.gitignore` ile GitHub’a dahil edilmemiştir.

---

