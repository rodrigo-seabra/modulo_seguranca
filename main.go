package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"runtime"
)

type DeviceInfo struct {
	Hostname        string `json:"hostname"`
	OperatingSystem string `json:"operatingSystem"`
	Architecture    string `json:"architecture"`
	AgentVersion    string `json:"agentVersion"`
}

func main() {
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/device", handleDevice)

	address := "127.0.0.1:38291"

	log.Println("Security Agent running at http://" + address)

	if err := http.ListenAndServe(address, nil); err != nil {
		log.Fatal(err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": "1.0.0",
	})
}

func handleDevice(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()

	info := DeviceInfo{
		Hostname:        hostname,
		OperatingSystem: runtime.GOOS,
		Architecture:    runtime.GOARCH,
		AgentVersion:    "1.0.0",
	}

	writeJSON(w, http.StatusOK, info)
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println(err)
	}
}