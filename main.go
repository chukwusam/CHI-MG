package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type appointmentRequest struct {
	FullName  string `json:"fullName"`
	Phone     string `json:"phone"`
	Email     string `json:"email"`
	DOB       string `json:"dob"`
	Service   string `json:"service"`
	Location  string `json:"location"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	VisitType string `json:"visitType"`
	Message   string `json:"message"`
}

type apiResponse struct {
	OK          bool     `json:"ok"`
	ID          int64    `json:"id,omitempty"`
	Message     string   `json:"message,omitempty"`
	Error       string   `json:"error,omitempty"`
	Fields      []string `json:"fields,omitempty"`
	SubmittedAt string   `json:"submittedAt,omitempty"`
}

type server struct {
	db      *sql.DB
	baseDir string
}

func main() {
	baseDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("failed to get working directory: %v", err)
	}

	dbPath := filepath.Join(baseDir, "appointments.db")
	db, err := openDB(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	s := &server{
		db:      db,
		baseDir: baseDir,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/appointments", s.handleAppointments)
	mux.HandleFunc("/", s.handleStatic)

	addr := "127.0.0.1:8000"
	srv := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("CHIMG site running at http://%s\n", addr)
	fmt.Printf("Appointment submissions will be saved to: %s\n", dbPath)
	fmt.Println("Press Ctrl+C to stop.")

	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
}

func openDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// SQLite is safest with a single writer connection in this simple app.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	schema := `
CREATE TABLE IF NOT EXISTS appointments (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	full_name TEXT NOT NULL,
	phone TEXT NOT NULL,
	email TEXT NOT NULL,
	dob TEXT,
	service TEXT NOT NULL,
	location TEXT NOT NULL,
	preferred_date TEXT NOT NULL,
	preferred_time TEXT NOT NULL,
	visit_type TEXT,
	message TEXT,
	submitted_at TEXT NOT NULL,
	ip_address TEXT
);`

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func (s *server) handleAppointments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, apiResponse{OK: false, Error: "Method not allowed."})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB
	defer r.Body.Close()

	var req appointmentRequest
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Error: "Invalid JSON payload."})
		return
	}

	req.normalize()

	missing := req.missingFields()
	if len(missing) > 0 {
		writeJSON(w, http.StatusBadRequest, apiResponse{
			OK:     false,
			Error:  "Missing required fields.",
			Fields: missing,
		})
		return
	}

	if !isValidEmail(req.Email) {
		writeJSON(w, http.StatusBadRequest, apiResponse{OK: false, Error: "Please provide a valid email address."})
		return
	}

	submittedAt := time.Now().UTC().Format(time.RFC3339)
	ip := clientIP(r)

	res, err := s.db.Exec(`
		INSERT INTO appointments (
			full_name, phone, email, dob, service, location,
			preferred_date, preferred_time, visit_type, message,
			submitted_at, ip_address
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		req.FullName,
		req.Phone,
		req.Email,
		req.DOB,
		req.Service,
		req.Location,
		req.Date,
		req.Time,
		defaultVisitType(req.VisitType),
		req.Message,
		submittedAt,
		ip,
	)
	if err != nil {
		log.Printf("insert appointment error: %v", err)
		writeJSON(w, http.StatusInternalServerError, apiResponse{OK: false, Error: "Could not save appointment request."})
		return
	}

	id, _ := res.LastInsertId()

	writeJSON(w, http.StatusOK, apiResponse{
		OK:          true,
		ID:          id,
		Message:     "Appointment request saved.",
		SubmittedAt: submittedAt,
	})
}

func (s *server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Prevent serving sensitive/internal files.
	urlPath := path.Clean("/" + r.URL.Path)
	base := strings.ToLower(path.Base(urlPath))
	if base == "." || base == "/" {
		base = "index.html"
	}
	blockedExts := []string{".db", ".go", ".mod", ".sum"}
	for _, ext := range blockedExts {
		if strings.HasSuffix(base, ext) {
			http.NotFound(w, r)
			return
		}
	}
	if base == "server.py" || base == "readme.md" {
		// README is harmless, but keep the public surface to the site assets.
		if base == "server.py" {
			http.NotFound(w, r)
			return
		}
	}

	// Default to index.html for root.
	if urlPath == "/" {
		http.ServeFile(w, r, filepath.Join(s.baseDir, "index.html"))
		return
	}

	// Serve only files from the site directory.
	rel := strings.TrimPrefix(urlPath, "/")
	fullPath := filepath.Join(s.baseDir, filepath.FromSlash(rel))

	// Ensure the resolved path stays within baseDir.
	absBase, err := filepath.Abs(s.baseDir)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	absTarget, err := filepath.Abs(fullPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if absTarget != absBase && !strings.HasPrefix(absTarget, absBase+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}

	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, fullPath)
}

func (r *appointmentRequest) normalize() {
	r.FullName = strings.TrimSpace(r.FullName)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.TrimSpace(r.Email)
	r.DOB = strings.TrimSpace(r.DOB)
	r.Service = strings.TrimSpace(r.Service)
	r.Location = strings.TrimSpace(r.Location)
	r.Date = strings.TrimSpace(r.Date)
	r.Time = strings.TrimSpace(r.Time)
	r.VisitType = strings.TrimSpace(r.VisitType)
	r.Message = strings.TrimSpace(r.Message)
}

func (r *appointmentRequest) missingFields() []string {
	missing := []string{}
	if r.FullName == "" {
		missing = append(missing, "fullName")
	}
	if r.Phone == "" {
		missing = append(missing, "phone")
	}
	if r.Email == "" {
		missing = append(missing, "email")
	}
	if r.Service == "" {
		missing = append(missing, "service")
	}
	if r.Location == "" {
		missing = append(missing, "location")
	}
	if r.Date == "" {
		missing = append(missing, "date")
	}
	if r.Time == "" {
		missing = append(missing, "time")
	}
	return missing
}

func isValidEmail(email string) bool {
	at := strings.Index(email, "@")
	if at <= 0 || at == len(email)-1 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

func defaultVisitType(v string) string {
	if strings.TrimSpace(v) == "" {
		return "In-person visit"
	}
	return v
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func writeJSON(w http.ResponseWriter, status int, payload apiResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

