package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"runtime"
	"time"

	"hostbr-seguranca/internal/deviceid"
	"hostbr-seguranca/internal/keystore"
	"hostbr-seguranca/internal/netinfo"
)

const agentVersion = "1.0.0"

type devicePayload struct {
	DeviceID        string `json:"deviceId"`
	MacHash         string `json:"macHash"`
	LocalIP         string `json:"localIp"`
	PublicKeyBase64 string `json:"publicKey"`
	Hostname        string `json:"hostname"`
	OperatingSystem string `json:"operatingSystem"`
	Architecture    string `json:"architecture"`
	AgentVersion    string `json:"agentVersion"`
	InterfaceName   string `json:"interfaceName,omitempty"`
}

type signRequestBody struct {
	Nonce string `json:"nonce"`
}

type signResponseBody struct {
	Signature string `json:"signature"`
	Algorithm string `json:"algorithm"`
}

func main() {
	if handleInstallFlag() {
		return
	}

	pub, priv, err := keystore.LoadOrCreate()
	if err != nil {
		log.Fatalf("keystore: %v", err)
	}

	started := time.Now()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		handleHealth(w, r, started)
	})
	mux.HandleFunc("GET /device", func(w http.ResponseWriter, r *http.Request) {
		handleDevice(w, r, pub)
	})
	mux.HandleFunc("POST /device/sign", func(w http.ResponseWriter, r *http.Request) {
		handleDeviceSign(w, r, priv)
	})

	handler := corsMiddleware(mux, parseAllowedOrigins())

	address := listenAddress()
	log.Println("Security Agent running at http://" + address)

	if err := http.ListenAndServe(address, handler); err != nil {
		log.Fatal(err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request, started time.Time) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"version": agentVersion,
		"uptime":  time.Since(started).Round(time.Second).String(),
	})
}

func handleDevice(w http.ResponseWriter, r *http.Request, pub ed25519.PublicKey) {
	hostname, _ := os.Hostname()

	did, err := deviceid.Resolve()
	if err != nil {
		log.Println("deviceid:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "falha ao resolver deviceId"})
		return
	}

	ninfo, err := netinfo.Collect()
	if err != nil {
		log.Println("netinfo:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "falha ao coletar rede"})
		return
	}

	writeJSON(w, http.StatusOK, devicePayload{
		DeviceID:        did,
		MacHash:         ninfo.MacHash,
		LocalIP:         ninfo.LocalIP,
		PublicKeyBase64: keystore.EncodePublicBase64(pub),
		Hostname:        hostname,
		OperatingSystem: runtime.GOOS,
		Architecture:    runtime.GOARCH,
		AgentVersion:    agentVersion,
		InterfaceName:   ninfo.InterfaceName,
	})
}

func handleDeviceSign(w http.ResponseWriter, r *http.Request, priv ed25519.PrivateKey) {
	var body signRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON inválido"})
		return
	}
	if body.Nonce == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nonce obrigatório"})
		return
	}

	sig := ed25519.Sign(priv, []byte(body.Nonce))
	writeJSON(w, http.StatusOK, signResponseBody{
		Signature: base64.StdEncoding.EncodeToString(sig),
		Algorithm: "ed25519",
	})
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Println(err)
	}
}
