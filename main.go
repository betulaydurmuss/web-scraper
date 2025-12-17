package main 

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
	"strings"
	"github.com/gocolly/colly/v2"
	"github.com/chromedp/chromedp"
)

func main (){
	if len(os.Args) < 2 {
		fmt.Println("Hata: Lütfen bir URL girin.")
		fmt.Println("Örnek: go run main.go <url>")
		return
	}
	hedefURL := os.Args[1]
	fmt.Printf("Hedef site : %s\n", hedefURL)


opts := append(chromedp.DefaultExecAllocatorOptions[:],
chromedp.Flag("headless", true),
chromedp.WindowSize(1920, 1080),
chromedp.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
)

allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
defer cancel()

ctx, cancel := chromedp.NewContext(allocCtx)
defer cancel()

ctx, cancel = context.WithTimeout(ctx, 90*time.Second)
defer cancel()

var resimVerisi []byte
var err error

maxDeneme :=3
for i := 0 ; i < maxDeneme ; i++ {
	fmt.Printf("Deneme %d/%d : Siteye bağlanıyor...\n", i+1, maxDeneme)

	err := chromedp.Run(ctx,
	chromedp.Navigate(hedefURL),
	chromedp.Sleep(2*time.Second),
	chromedp.FullScreenshot(&resimVerisi, 90),
)
if err == nil {
	fmt.Println("Başarılı")
	break
}
fmt.Printf("Hata oluştu : %v", err)

if i < maxDeneme -1 {
	fmt.Println("3 saniye beklemede tekrar denenecek")
	time.Sleep(3*time.Second)
} 
}


if err != nil {
	log.Fatalf("%d defa deneme yapıldı başarısız.Hata oluştu : %v", maxDeneme, err)
}


err = os.WriteFile("screenshot.png", resimVerisi, 0644)
if err != nil {
	log.Fatalf("Resim kaydedilirken hata oluştu : %v", err)
}
fmt.Println("Ekran görüntüsü screenshot.png dosyasına kaydedildi.")

c := colly.NewCollector(
	colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
)

var htmlVerisi []byte
var linkler []string

c.OnResponse(func(r *colly.Response){
	fmt.Println("HTML verisi alındı.")
	htmlVerisi = r.Body
})

c.OnHTML("a[href]", func(e *colly.HTMLElement){
	link := e.Attr("href")
	tamLink := e.Request.AbsoluteURL(link)
	if strings.Contains(tamLink, hedefURL){
		linkler = append(linkler, tamLink)
	}
})

c.OnError(func(r *colly.Response, err error){
	fmt.Println("Colly hatası : ", err)
})

fmt.Println("Site taranıyor...")
err = c.Visit(hedefURL)
if err != nil {
	log.Printf("Siteye bağlanamadı : %v", err)
}

err =  os.WriteFile("output.txt", htmlVerisi, 0644)
if err != nil {
	log.Fatalf("HTML kaydedilirken hata oluştu : %v", err)
}
fmt.Println("HTML içeriği output.txt dosyasına kaydedildi")

linkMetni := strings.Join(linkler, "\n")

err = os.WriteFile("linkler.txt", []byte(linkMetni), 0644)
if err != nil {
	log.Fatalf("Linkler kaydedilirken hata oluştu : %v", err)
}
fmt.Printf("%d adet link linkler dosyasına kaydedildi.\n", len(linkler))

}