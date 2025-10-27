package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/jung-kurt/gofpdf"
)

// Student represents the student data structure from the backend API
type Student struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	SystemAccess      bool   `json:"systemAccess"`
	Phone             string `json:"phone"`
	Gender            string `json:"gender"`
	DOB               string `json:"dob"`
	Class             string `json:"class"`
	Section           string `json:"section"`
	Roll              string `json:"roll"`
	FatherName        string `json:"fatherName"`
	FatherPhone       string `json:"fatherPhone"`
	MotherName        string `json:"motherName"`
	MotherPhone       string `json:"motherPhone"`
	GuardianName      string `json:"guardianName"`
	GuardianPhone     string `json:"guardianPhone"`
	RelationOfGuardian string `json:"relationOfGuardian"`
	CurrentAddress    string `json:"currentAddress"`
	PermanentAddress  string `json:"permanentAddress"`
	AdmissionDate     string `json:"admissionDate"`
	ReporterName      string `json:"reporterName"`
}

// Config holds configuration values
type Config struct {
	BackendURL           string
	Port                 string
	ServiceAuthUsername  string
	ServiceAuthPassword  string
}

var config Config

func init() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	config = Config{
		BackendURL:           getEnv("BACKEND_URL", "http://backend:5007"),
		Port:                 getEnv("PORT", "8080"),
		ServiceAuthUsername:  getEnv("SERVICE_AUTH_USERNAME", "service_user"),
		ServiceAuthPassword:  getEnv("SERVICE_AUTH_PASSWORD", "service_pass"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// fetchStudentData fetches student data from the backend API
func fetchStudentData(studentID int) (*Student, error) {
	url := fmt.Sprintf("%s/api/v1/service/students/%d", config.BackendURL, studentID)
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add basic authentication
	auth := base64.StdEncoding.EncodeToString([]byte(config.ServiceAuthUsername + ":" + config.ServiceAuthPassword))
	req.Header.Set("Authorization", "Basic "+auth)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch student data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("backend API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	var student Student
	if err := json.Unmarshal(body, &student); err != nil {
		return nil, fmt.Errorf("failed to unmarshal student data: %v", err)
	}

	return &student, nil
}

// generatePDF creates a PDF report for the student
func generatePDF(student *Student) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Set font
	pdf.SetFont("Arial", "B", 16)
	pdf.Cell(0, 10, "Student Report")

	// Add some spacing
	pdf.Ln(10)

	// Set font for content
	pdf.SetFont("Arial", "", 12)

	// Student basic information
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Basic Information")
	pdf.Ln(5)
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 6, "Student ID:")
	pdf.Cell(0, 6, strconv.Itoa(student.ID))
	pdf.Ln(6)

	pdf.Cell(40, 6, "Name:")
	pdf.Cell(0, 6, student.Name)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Email:")
	pdf.Cell(0, 6, student.Email)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Phone:")
	pdf.Cell(0, 6, student.Phone)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Gender:")
	pdf.Cell(0, 6, student.Gender)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Date of Birth:")
	pdf.Cell(0, 6, student.DOB)
	pdf.Ln(10)

	// Academic information
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Academic Information")
	pdf.Ln(5)
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 6, "Class:")
	pdf.Cell(0, 6, student.Class)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Section:")
	pdf.Cell(0, 6, student.Section)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Roll Number:")
	pdf.Cell(0, 6, student.Roll)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Admission Date:")
	pdf.Cell(0, 6, student.AdmissionDate)
	pdf.Ln(10)

	// Family information
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Family Information")
	pdf.Ln(5)
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 6, "Father Name:")
	pdf.Cell(0, 6, student.FatherName)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Father Phone:")
	pdf.Cell(0, 6, student.FatherPhone)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Mother Name:")
	pdf.Cell(0, 6, student.MotherName)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Mother Phone:")
	pdf.Cell(0, 6, student.MotherPhone)
	pdf.Ln(6)

	if student.GuardianName != "" {
		pdf.Cell(40, 6, "Guardian Name:")
		pdf.Cell(0, 6, student.GuardianName)
		pdf.Ln(6)

		pdf.Cell(40, 6, "Guardian Phone:")
		pdf.Cell(0, 6, student.GuardianPhone)
		pdf.Ln(6)

		pdf.Cell(40, 6, "Relation:")
		pdf.Cell(0, 6, student.RelationOfGuardian)
		pdf.Ln(6)
	}

	pdf.Ln(10)

	// Address information
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Address Information")
	pdf.Ln(5)
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 6, "Current Address:")
	pdf.Cell(0, 6, student.CurrentAddress)
	pdf.Ln(6)

	pdf.Cell(40, 6, "Permanent Address:")
	pdf.Cell(0, 6, student.PermanentAddress)
	pdf.Ln(10)

	// Footer
	pdf.SetFont("Arial", "I", 10)
	pdf.Cell(0, 6, fmt.Sprintf("Generated on: %s", time.Now().Format("2006-01-02 15:04:05")))

	// Generate PDF bytes
	var buf bytes.Buffer
	err := pdf.Output(&buf)
	if err != nil {
		return nil, fmt.Errorf("failed to generate PDF: %v", err)
	}

	return buf.Bytes(), nil
}

// handleStudentReport handles the GET /api/v1/students/:id/report endpoint
func handleStudentReport(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	studentIDStr := vars["id"]

	studentID, err := strconv.Atoi(studentIDStr)
	if err != nil {
		http.Error(w, "Invalid student ID", http.StatusBadRequest)
		return
	}

	// Fetch student data from backend
	student, err := fetchStudentData(studentID)
	if err != nil {
		log.Printf("Error fetching student data: %v", err)
		http.Error(w, "Failed to fetch student data", http.StatusInternalServerError)
		return
	}

	// Generate PDF
	pdfBytes, err := generatePDF(student)
	if err != nil {
		log.Printf("Error generating PDF: %v", err)
		http.Error(w, "Failed to generate PDF", http.StatusInternalServerError)
		return
	}

	// Set headers for PDF download
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=student_%d_report.pdf", studentID))
	w.Header().Set("Content-Length", strconv.Itoa(len(pdfBytes)))

	// Write PDF to response
	w.Write(pdfBytes)
}

// handleHealth handles health check endpoint
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"service": "go-service",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func main() {
	r := mux.NewRouter()

	// API routes
	api := r.PathPrefix("/app").Subrouter()
	api.HandleFunc("/students/{id}/report", handleStudentReport).Methods("GET")

	// Health check endpoint
	r.HandleFunc("/health", handleHealth).Methods("GET")

	// Start server
	log.Printf("Starting Go PDF service on port %s", config.Port)
	log.Printf("Backend URL: %s", config.BackendURL)
	
	if err := http.ListenAndServe(":"+config.Port, r); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
