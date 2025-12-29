

package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/smtp"
	"net/url"
	"sync"
	"time"

	"google.golang.org/genai" // Offical Google GenAI SDK
	"modernc.org/sqlite"    // sqlite driver
)

// CONFIGS
const (
	MainTargetURL       = "http://localhost:8000" // Target API adress (Could be yours or something like AWS)
	GeminiKey           = "Sorry no free key for you"
	ListenPort          = ":8080" //Reverse Proxy API listen Port
	BruteForceThreshold = 100 //how many attemps for potantional brute force attacks
	AlertCooldown       = 10 * time.Minute

	// SMTP Settings (Use your smtp info)
	SMTPServer   = "smtp.gmail.com"
	SMTPPort     = "587"
	SenderEmail  = "your@gmail.com"
	AppPassword  = "xxxx xxxx xxxx xxxx" 
)
// DATA STRUCTURES

type Receiver struct {
	Name, Email string
}

// Team Members
var NotificationList = []Receiver{
	{Name: "Ozan Utku Seyis", Email: "ozanutkuseyis@gmail.com"},
}

// AttackTracker: Brute-force counter
type AttackTracker struct {
	mu        sync.Mutex
	count     map[string]int
	lastAlert map[string]time.Time
}

var (
	db      *sql.DB
	client  *genai.Client
	ctx     = context.Background()
	tracker = &AttackTracker{
		count:     make(map[string]int),
		lastAlert: make(map[string]time.Time),
	}
)

// INITIALIZER

func init() {
	var err error
	
	// 1. Initialize SQLite
	db, err = sql.Open("sqlite", "./sentinel.db")
	if err != nil {
		log.Fatal("SQLite connection failed: ", err)
	}
	//our only table
	db.Exec(`CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT, 
		timestamp DATETIME, 
		endpoint TEXT, 
		error_log TEXT, 
		ai_suggestion TEXT, 
		status_code INTEGER
	);`)

	// 2. Initialize Gemini
	client, err = genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: GeminiKey,
	})
	if err != nil {
		log.Fatal("Gemini Client initialization failed: ", err)
	}
}
// --- MAIN PROXY ENGINE ---

func main() {
	target, _ := url.Parse(MainTargetURL)
	proxy := httputil.NewSingleHostReverseProxy(target)

	proxy.ModifyResponse = func(r *http.Response) error {
		// Exception: Log 505 but don't notify (False Integration, not our problem)
		if r.StatusCode == 505 {
			db.Exec("INSERT INTO logs (timestamp, endpoint, error_log, status_code) VALUES (?, ?, ?, ?)", 
				time.Now(), r.Request.URL.Path, "HTTP Version Not Supported", 505)
			return nil
		}

		if r.StatusCode >= 400 {
			body, _ := io.ReadAll(r.Body)
			r.Body = io.NopCloser(bytes.NewBuffer(body))

			// Check for Brute Force patterns
			if r.StatusCode == 401 || r.StatusCode == 403 {
				handleSecurityCheck(r.Request.URL.Path)
			}

			fmt.Printf(" Captured %d on %s. Calling Gemini...\n", r.StatusCode, r.Request.URL.Path)
			go handleFailure(string(body), r.Request.URL.Path, r.StatusCode)
		}
		return nil
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		r.Host = target.Host
		proxy.ServeHTTP(w, r)
	})

	fmt.Printf("Sentinel-AI Running on %s\nTarget: %s\n", ListenPort, MainTargetURL)
	log.Fatal(http.ListenAndServe(ListenPort, nil))
}

// CORE FUNCTIONS

func handleFailure(errLog, path string, code int) {
	// Custom prompt for AI diagnostics 
	prompt := fmt.Sprintf("Act as Senior Software Dev. Path %s gave HTTP %d error. Log: %s. Suggest fix.", path, code, errLog)
	
	// Using the model from google's example change as you like
	result, err := client.Models.GenerateContent(ctx, "gemini-2.5-flash", genai.Text(prompt), nil)
	
	suggestion := "AI Diagnostic Failed"
	if err == nil {
		suggestion = result.Text()
	}

	//  Insert and stuff
	db.Exec("INSERT INTO logs (timestamp, endpoint, error_log, ai_suggestion, status_code) VALUES (?, ?, ?, ?, ?)",
		time.Now(), path, errLog, suggestion, code)

	// Send email for server-side errors (5xx)
	if code >= 500 {
		for _, person := range NotificationList {
			sendDiagnosticEmail(person, path, errLog, suggestion, code)
		}
	}
}

func handleSecurityCheck(path string) {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()
	tracker.count[path]++
	if tracker.count[path] >= BruteForceThreshold {
		if last, ex := tracker.lastAlert[path]; !ex || time.Since(last) > AlertCooldown {
			fmt.Printf(" Security Alert: Potential Brute-Force on %s\n", path)
			// sendSecurityEmail call...
			tracker.lastAlert[path] = time.Now()
			tracker.count[path] = 0
		}
	}
}

// --- SMTP EMAILING ---

func sendDiagnosticEmail(user Receiver, path, errLog, suggestion string, code int) {

	toHeader := fmt.Sprintf("To: %s <%s>\n", user.Name, user.Email)
	subjectHeader := fmt.Sprintf("Subject:  Sentinel-AI Diagnostic [%d] for %s\n", code, path)
	mimeHeader := "MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\n\n"
	
	content := fmt.Sprintf(`
		<h3>Hi %s,</h3>
		<p>Critical error at <b>%s</b> (Status: %d)</p>
		<p><b>Error Log:</b> <pre>%s</pre></p>
		<hr>
		<h4>🤖 AI Fix Suggestion:</h4>
		<p>%s</p>
	`, user.Name, path, code, errLog, suggestion)


	message := []byte(toHeader + subjectHeader + mimeHeader + content)

	auth := smtp.PlainAuth("", SenderEmail, AppPassword, SMTPServer)
	err := smtp.SendMail(SMTPServer+":"+SMTPPort, auth, SenderEmail, []string{user.Email}, message)
	
	if err != nil {
		fmt.Printf("Failed to send diagnostic email to %s\n", user.Email)
	} else {
		fmt.Printf("Diagnostic email successfully sent to %s\n", user.Name)
	}
}

// --- Security Email ---
func sendSecurityEmail(user Receiver, path string, attempts int) {
	toHeader := fmt.Sprintf("To: %s <%s>\n", user.Name, user.Email)
	subjectHeader := "Subject:SECURITY ALERT: Brute Force Detected\n"
	
	body := fmt.Sprintf("Hello %s,\n\nWe detected %d failed authentication attempts on: %s", user.Name, attempts, path)
	
	message := []byte(toHeader + subjectHeader + "\n" + body)

	auth := smtp.PlainAuth("", SenderEmail, AppPassword, SMTPServer)
	err := smtp.SendMail(SMTPServer+":"+SMTPPort, auth, SenderEmail, []string{user.Email}, message)
	
	if err != nil {
		fmt.Printf("Failed to send security alert to %s\n", user.Email)
	} else {
		fmt.Printf(" Security alert successfully sent to %s\n", user.Name)
	}
}
