package api

import (
	"encoding/json"
	"mime"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nazarrbek/vacancies-parser/internal/models"
)

type SafeMap struct {
	tasks   map[string]models.Task
	tasksMU sync.Mutex
}
type Response struct {
}

var tasksMap = SafeMap{tasks: make(map[string]models.Task)}

func StatusChecker(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
func StartParsingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "invalid method", http.StatusMethodNotAllowed)
		return
	}
	contentType := r.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "application/json" {
		http.Error(w, "invalid content-type", http.StatusUnsupportedMediaType)
		return
	}
	var requestParse models.ParseRequest
	err = json.NewDecoder(r.Body).Decode(&requestParse)
	if err != nil {
		http.Error(w, "error with decoding", http.StatusNotAcceptable)
		return
	}
	if len(requestParse.Keywords) < 1 || requestParse.Keywords[0] == "" {
		http.Error(w, "keywords are empty", http.StatusBadRequest)
		return
	}
	if requestParse.Pages == 0 {
		requestParse.Pages = 5
	}
	var task models.Task
	task.ID = uuid.NewString()
	task.Keywords = requestParse.Keywords
	task.Area = requestParse.Area
	task.Pages = requestParse.Pages
	task.PerPage = requestParse.PerPage
	task.SendTelegram = requestParse.SendTelegram
	task.Status = "PENDING"

	tasksMap.tasksMU.Lock()
	tasksMap.tasks[task.ID] = task
	tasksMap.tasksMU.Unlock()
	go func() {
		time.Sleep(5 * time.Second)
		task.Status = "IN_PROGRESS"
		tasksMap.tasksMU.Lock()
		defer tasksMap.tasksMU.Unlock()
		tasksMap.tasks[task.ID] = task
	}()
	type Response struct {
		Status string `json:"status"`
		TaskID string `json:"task_id"`
	}
	data := Response{
		Status: task.Status,
		TaskID: task.ID,
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	err = json.NewEncoder(w).Encode(data)
	if err != nil {
		http.Error(w, "error with encoding", http.StatusNotAcceptable)
	}
}
