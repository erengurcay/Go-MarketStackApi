package main

import (
	"fmt"
	"io" // Gelen veriyi okumak için eklendi
	"log"
	"net/http" // Hem sunucu hem de İSTEMCİ (client) olarak kullanacağız
)

// !!! 1. ADIMDA ALDIĞINIZ ANAHTARI BURAYA YAPIŞTIRIN !!!
const marketstackApiKey = "-----"

// anaSayfaHandler: Kullanıcıyı ana sayfada yönlendiren fonksiyon
func anaSayfaHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8") // Cevap tipini HTML olarak belirle
	fmt.Fprintf(w, "<h1>Hisse Senedi API Sunucusu</h1>")
	fmt.Fprintf(w, "<p>Hisse senedi verisi almak için lütfen tarayıcınızın adres çubuğuna şöyle bir istek atın:</p>")
	fmt.Fprintf(w, "<p><b>/hisse?sembol=MSFT</b> (Microsoft için)</p>")
	fmt.Fprintf(w, "<p><b>/hisse?sembol=AAPL</b> (Apple için)</p>")
}

// hisseHandler: Marketstack API'sine bağlanıp veriyi çekecek asıl fonksiyon
func hisseHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Kullanıcının isteğinden 'sembol' parametresini al
	// Örn: /hisse?sembol=AAPL -> "AAPL" değerini alır
	sembol := r.URL.Query().Get("sembol")

	// 2. Sembol girilmemişse hata ver
	if sembol == "" {
		http.Error(w, "Hata: Lütfen 'sembol' parametresi girin. (Örn: /hisse?sembol=AAPL)", http.StatusBadRequest)
		return // Fonksiyonu burada durdur
	}

	// 3. Marketstack API'sine atacağımız isteğin URL'ini oluştur
	apiURL := fmt.Sprintf("http://api.marketstack.com/v1/eod?access_key=%s&symbols=%s", marketstackApiKey, sembol)

	// 4. Go'nun HTTP istemcisi (client) ile Marketstack'e GET isteği at
	resp, err := http.Get(apiURL)
	if err != nil {
		log.Printf("Marketstack API'sine bağlanırken hata: %v", err)
		http.Error(w, "API sunucusuna bağlanılamadı.", http.StatusInternalServerError)
		return
	}
	// 'defer' bu fonksiyon biterken 'resp.Body.Close()' komutunu çalıştırır.
	// Bu, kaynak sızıntısını önlemek için çok önemlidir.
	defer resp.Body.Close()

	// 5. Marketstack'ten gelen cevabın (JSON) gövdesini oku
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Marketstack yanıtını okurken hata: %v", err)
		http.Error(w, "API yanıtı okunamadı.", http.StatusInternalServerError)
		return
	}

	// 6. Gelen cevabı (JSON) değiştirmeden doğrudan kendi kullanıcımıza gönder
	// Cevabın JSON olduğunu tarayıcıya söylüyoruz
	w.Header().Set("Content-Type", "application/json")
	w.Write(body) // 'body' (JSON verisi) tarayıcıya yazdırılır
}

func main() {
	// İki farklı URL yolu (route) tanımlıyoruz:
	http.HandleFunc("/", anaSayfaHandler)   // Ana sayfa için
	http.HandleFunc("/hisse", hisseHandler) // API isteğimiz için

	port := ":8080"
	fmt.Printf("Sunucu http://localhost%s adresinde başlatılıyor...\n", port)
	fmt.Println("Test etmek için tarayıcıda /hisse?sembol=AAPL adresine gidin.")

	// Sunucuyu başlat
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
