package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// --> Request structure
type URLRequest struct {
	URLs []string `json:"urls"`
}

//--> Response structure
type URLResponse struct {
	URL           string `json:"url"`
	Status        string `json:"status"`
	StatusCode    int    `json:"status_code"`
	ResponseTime  int64  `json:"response_time_ms"`
}

//--> Function to check single URL
func checkURL(url string, wg *sync.WaitGroup, results chan<- URLResponse) {
	defer wg.Done()

	start := time.Now()
	resp, err := http.Get(url)

	duration := time.Since(start).Milliseconds()

	if err != nil {
		results <- URLResponse{
			URL:          url,
			Status:       "DOWN",
			StatusCode:   0,
			ResponseTime: duration,
		}
		return
	}
	defer resp.Body.Close()

	status := "DOWN"
	if resp.StatusCode >= 200 && resp.StatusCode < 400 {
		status = "UP"
	}

	results <- URLResponse{
		URL:          url,
		Status:       status,
		StatusCode:   resp.StatusCode,
		ResponseTime: duration,
	}
}


func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method allowed", http.StatusMethodNotAllowed)
		return
	}

	var request URLRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	var wg sync.WaitGroup
	results := make(chan URLResponse, len(request.URLs))

	for _, url := range request.URLs {
		wg.Add(1)
		go checkURL(url, &wg, results)
	}

	wg.Wait()
	close(results)

	var responses []URLResponse
	for result := range results {
		responses = append(responses, result)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func main() {
	http.HandleFunc("/check", healthCheckHandler)

	log.Println("Server running on port 8081...")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
