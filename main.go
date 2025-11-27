package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// CheckRequest представляет запрос на проверку ссылок
type CheckRequest struct {
	Links []string `json:"links"`
}

// CheckResponse представляет ответ на проверку ссылок
type CheckResponse struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

// ReportRequest представляет запрос на получение отчета
type ReportRequest struct {
	LinksList []int `json:"links_list"`
}

// CheckResult представляет результат проверки группы ссылок
type CheckResult struct {
	ID    int               `json:"id"`
	Links map[string]string `json:"links"`
	Time  time.Time         `json:"time"`
}

var (
	resultsStore = make(map[int]*CheckResult)
	storeMutex   = sync.RWMutex{}
	currentID    = 1
)

func main() {
	// Создаем маршрутизатор
	mux := http.NewServeMux()

	// Регистрируем обработчики
	mux.HandleFunc("/check", checkHandler)
	mux.HandleFunc("/report", reportHandler)

	// Создаем сервер
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Загружаем сохраненные данные при запуске
	loadData()

	// Горутина для сохранения данных каждые 10 секунд
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			saveData()
		}
	}()

	// Канал для получения сигналов завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// Запускаем сервер в отдельной горутине
	go func() {
		log.Println("Сервер запущен на порту 8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	// Ожидаем сигнала завершения
	<-stop
	log.Println("Останавливаем сервер...")

	// Сохраняем данные перед остановкой
	saveData()

	// Создаем контекст с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Останавливаем сервер
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при остановке сервера: %v", err)
	}

	log.Println("Сервер остановлен")
}

// checkHandler обрабатывает запросы на проверку ссылок
func checkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	// Проверяем ссылки
	result := make(map[string]string)
	for _, link := range req.Links {
		status := checkLink(link)
		result[link] = status
	}

	// Сохраняем результат
	storeMutex.Lock()
	checkResult := &CheckResult{
		ID:    currentID,
		Links: result,
		Time:  time.Now(),
	}
	resultsStore[currentID] = checkResult
	id := currentID
	currentID++
	storeMutex.Unlock()

	// Формируем ответ
	resp := CheckResponse{
		Links:    result,
		LinksNum: id,
	}

	w.Header().Set("Content-Type", "application/json")
	jsonData, err := json.Marshal(resp)
	if err != nil {
		http.Error(w, "Ошибка при маршалинге ответа", http.StatusInternalServerError)
		return
	}
	w.Write(jsonData)
}

// reportHandler обрабатывает запросы на получение отчета
func reportHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	// Генерируем PDF отчет
	pdfContent, err := generatePDFReport(req.LinksList)
	if err != nil {
		http.Error(w, "Ошибка генерации отчета: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Отправляем PDF
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")
	w.Write(pdfContent)
}

// checkLink проверяет доступность ссылки
func checkLink(url string) string {
	// Добавляем префикс http:// если его нет
	fullURL := url
	if !(len(url) > 7 && (url[:7] == "http://" || url[:8] == "https://")) {
		fullURL = "http://" + url
	}

	// Выполняем HEAD-запрос для проверки доступности
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	resp, err := client.Head(fullURL)
	if err != nil {
		return "not avaliable"
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		return "avaliable"
	}

	return "not avaliable"
}
