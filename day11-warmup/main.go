package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type healthResponse struct {
	Status string `json:"status"`
	UpTimeSeconds int `json:"uptime_seconds"`
}

type helloResponse struct {
    Greeting string `json:"greeting"`
}

type echoRequest struct {
	Message string `json:"message"`
}

type echoResponse struct {
	Message string `json:"message"`
	ReceivedAt string `json:"received_at"`
}

type statusRecorder struct {
    http.ResponseWriter  // embedding — все методы ResponseWriter теперь есть у statusRecorder "бесплатно"
    status int
}

// переопределяем только WriteHeader, чтобы запомнить код
func (sr *statusRecorder) WriteHeader(code int) {
    sr.status = code
    sr.ResponseWriter.WriteHeader(code)  // передаём дальше настоящему writer'у
}

func Logger(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}  // дефолт 200
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %v", r.Method, r.URL.Path, rec.status, time.Since(start))
    })
}
// ###########################################
func writeJSON(w http.ResponseWriter, status int, data any) {
    body, err := json.Marshal(data)
    if err != nil {
        http.Error(w, "encode error", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _, _ = w.Write(body)
}

func healthHandler(startTime time.Time) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uptime := time.Since(startTime).Seconds()
		resp := healthResponse {
			Status: "ok",
			UpTimeSeconds: int(uptime),
		}
		writeJSON(w, http.StatusOK, resp)
	}
} 

func helloHandler(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	if name == "" {
		http.Error(w, "name is required", http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusOK, helloResponse{
		Greeting: fmt.Sprintf("Hello, %s!", name),
	})

}

func echoHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)

    var req echoRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad json", http.StatusBadRequest)
        return
    }

    writeJSON(w, http.StatusOK, echoResponse{
        Message:    req.Message,
        ReceivedAt: time.Now().UTC().Format(time.RFC3339),
    })
}


func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler(time.Now()))
	mux.HandleFunc("GET /hello/{name}", helloHandler)
	mux.HandleFunc("POST /echo", echoHandler)

	srv := &http.Server{
    	Addr:              ":8080",
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
		Handler: Logger(mux),
	}
	fmt.Println("Сервер запущен на http://localhost:8080")
	
	if err := srv.ListenAndServe(); err != nil {
		panic(err)
	}

}