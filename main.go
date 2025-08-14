package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type Agent struct {
	ID       string `json:"id"`
	CodeName string `json:"codeName"`
	Status   string `json:"status"`
	Location string `json:"location"`
}

type ActivityLog struct {
	Timestamp string `json:"timestamp"`
	Agent     string `json:"agent"`
	Action    string `json:"action"`
	Location  string `json:"location"`
}

type MissionData struct {
	RiskLevel    string  `json:"riskLevel"`
	SuccessRate  float64 `json:"successRate"`
	ActiveAgents int     `json:"activeAgents"`
	LastUpdate   string  `json:"lastUpdate"`
}

type SystemStatus struct {
	Network    string `json:"network"`
	Database   string `json:"database"`
	Encryption string `json:"encryption"`
	Uptime     string `json:"uptime"`
}

var (
	agents = []Agent{
		{ID: "G-078W", CodeName: "VENGEFUL SPIRIT", Status: "active", Location: "Sector Alpha"},
		{ID: "G-079X", CodeName: "OBSIDIAN SENTINEL", Status: "standby", Location: "Sector Beta"},
		{ID: "G-080Y", CodeName: "SHADOW STRIKER", Status: "active", Location: "Sector Gamma"},
		{ID: "G-081Z", CodeName: "IRON FIST", Status: "compromised", Location: "Sector Delta"},
	}

	activityLogs = []ActivityLog{
		{Timestamp: "15/12/2024 14:30", Agent: "G-078W", Action: "Mission completed", Location: "Sector Alpha"},
		{Timestamp: "15/12/2024 14:25", Agent: "G-079X", Action: "Status update", Location: "Sector Beta"},
		{Timestamp: "15/12/2024 14:20", Agent: "G-080Y", Action: "Target acquired", Location: "Sector Gamma"},
		{Timestamp: "15/12/2024 14:15", Agent: "G-081Z", Action: "System breach detected", Location: "Sector Delta"},
	}

	missionData = MissionData{
		RiskLevel:    "Medium",
		SuccessRate:  87.5,
		ActiveAgents: 2,
		LastUpdate:   time.Now().Format("15/12/2024 14:30"),
	}

	systemStatus = SystemStatus{
		Network:    "online",
		Database:   "secure",
		Encryption: "active",
		Uptime:     "72h 14m",
	}
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func main() {
	r := mux.NewRouter()

	// Serve static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Main routes
	r.HandleFunc("/", handleDashboard).Methods("GET")
	r.HandleFunc("/command-center", handleCommandCenter).Methods("GET")
	r.HandleFunc("/agent-network", handleAgentNetwork).Methods("GET")
	r.HandleFunc("/operations", handleOperations).Methods("GET")
	r.HandleFunc("/intelligence", handleIntelligence).Methods("GET")
	r.HandleFunc("/systems", handleSystems).Methods("GET")

	// API endpoints for HTMX
	r.HandleFunc("/api/agents", handleAgentsAPI).Methods("GET")
	r.HandleFunc("/api/activity", handleActivityAPI).Methods("GET")
	r.HandleFunc("/api/mission", handleMissionAPI).Methods("GET")
	r.HandleFunc("/api/systems", handleSystemsAPI).Methods("GET")
	r.HandleFunc("/api/update-status", handleUpdateStatus).Methods("POST")

	// WebSocket for real-time updates
	r.HandleFunc("/ws", handleWebSocket)

	log.Println("Starting Tactical OPS server on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/dashboard.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "dashboard",
		"Agents":       agents,
		"ActivityLogs": activityLogs,
		"MissionData":  missionData,
		"SystemStatus": systemStatus,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleCommandCenter(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/command-center.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "command-center",
		"MissionData":  missionData,
		"SystemStatus": systemStatus,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleAgentNetwork(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/agent-network.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "agent-network",
		"Agents":       agents,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleOperations(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/operations.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "operations",
		"ActivityLogs": activityLogs,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleIntelligence(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/intelligence.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "intelligence",
		"MissionData":  missionData,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleSystems(w http.ResponseWriter, r *http.Request) {
	// Use template.Must to ensure templates are parsed correctly
	tmpl := template.Must(template.ParseFiles("templates/layout.html", "templates/systems.html"))
	
	data := map[string]interface{}{
		"Title":        "TACTICAL OPS",
		"Version":      "v2.1.7 CLASSIFIED",
		"ActiveSection": "systems",
		"SystemStatus": systemStatus,
	}
	
	err := tmpl.ExecuteTemplate(w, "layout", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func handleAgentsAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(agents)
}

func handleActivityAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(activityLogs)
}

func handleMissionAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(missionData)
}

func handleSystemsAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(systemStatus)
}

func handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	// Handle status updates via HTMX
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(`<div class="text-green-500 text-sm">Status updated successfully</div>`))
}

func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}
	defer conn.Close()

	// Send periodic updates
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			update := map[string]interface{}{
				"timestamp": time.Now().Format("15/12/2024 15:04:05"),
				"uptime":    systemStatus.Uptime,
			}
			
			if err := conn.WriteJSON(update); err != nil {
				log.Printf("WebSocket write failed: %v", err)
				return
			}
		}
	}
}
