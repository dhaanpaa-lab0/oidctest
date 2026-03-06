package auth

import (
	"bufio"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"nexussds.com/oidctest/views"
)

// ConfigStatus represents the state of the OIDC configuration
type ConfigStatus struct {
	IsValid  bool
	Message  string
	IsError  bool
}

// RequireConfigMiddleware redirects to config page if configuration is invalid
func RequireConfigMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip this check for admin config routes
		if strings.HasPrefix(r.URL.Path, "/admin/config") {
			next.ServeHTTP(w, r)
			return
		}

		// Check config status
		status := CheckConfigStatus()
		if !status.IsValid {
			log.Printf("⚠️  Configuration invalid, redirecting to /admin/config")
			log.Printf("Reason: %s", status.Message)
			http.Redirect(w, r, "/admin/config", http.StatusFound)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// CheckConfigStatus checks if the .env file exists and has required variables
func CheckConfigStatus() ConfigStatus {
	// Check if .env file exists
	if _, err := os.Stat(".env"); os.IsNotExist(err) {
		return ConfigStatus{
			IsValid: false,
			Message: "Configuration file (.env) not found. Please configure your OIDC settings below.",
			IsError: true,
		}
	}

	// Read and validate configuration
	config := readEnvFile()

	// Check required fields
	required := map[string]string{
		"OIDC_ISSUER":        "OIDC Issuer URL",
		"OIDC_CLIENT_ID":     "Client ID",
		"OIDC_CLIENT_SECRET": "Client Secret",
		"OIDC_REDIRECT_URI":  "Redirect URI",
		"SESSION_SECRET":     "Session Secret",
	}

	missing := []string{}
	for key, name := range required {
		value := config[key]
		if value == "" || strings.Contains(value, "your-") || strings.Contains(value, "change-this") {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return ConfigStatus{
			IsValid: false,
			Message: fmt.Sprintf("Missing or invalid configuration: %s. Please update your settings below.", strings.Join(missing, ", ")),
			IsError: true,
		}
	}

	// Validate session secret length
	if len(config["SESSION_SECRET"]) < 32 {
		return ConfigStatus{
			IsValid: false,
			Message: "Session secret must be at least 32 characters. Please update your configuration.",
			IsError: true,
		}
	}

	return ConfigStatus{
		IsValid: true,
		Message: "",
		IsError: false,
	}
}

// ShowConfigEditor displays the configuration editor form
func ShowConfigEditor(w http.ResponseWriter, r *http.Request) {
	config := readEnvFile()

	// Check if redirected due to missing config
	status := CheckConfigStatus()
	message := ""
	isError := false

	if !status.IsValid {
		message = status.Message
		isError = status.IsError
	}

	component := views.ConfigEditor(config, message, isError)
	w.Header().Set("Content-Type", "text/html")
	component.Render(r.Context(), w)
}

// SaveConfig handles saving the configuration to .env file
func SaveConfig(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Printf("Failed to parse form: %v", err)
		config := readEnvFile()
		component := views.ConfigEditor(config, "Failed to parse form data", true)
		w.Header().Set("Content-Type", "text/html")
		component.Render(r.Context(), w)
		return
	}

	// Extract configuration from form
	config := make(map[string]string)
	fields := []string{
		"OIDC_ISSUER",
		"OIDC_CLIENT_ID",
		"OIDC_CLIENT_SECRET",
		"OIDC_REDIRECT_URI",
		"OIDC_SCOPES",
		"SESSION_SECRET",
		"SESSION_MAX_AGE",
		"PORT",
	}

	for _, field := range fields {
		value := strings.TrimSpace(r.FormValue(field))
		if value != "" {
			config[field] = value
		}
	}

	// Validate required fields
	required := []string{"OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_REDIRECT_URI", "SESSION_SECRET"}
	for _, field := range required {
		if config[field] == "" {
			component := views.ConfigEditor(config, fmt.Sprintf("Required field '%s' is missing", field), true)
			w.Header().Set("Content-Type", "text/html")
			component.Render(r.Context(), w)
			return
		}
	}

	// Validate session secret length
	if len(config["SESSION_SECRET"]) < 32 {
		component := views.ConfigEditor(config, "SESSION_SECRET must be at least 32 characters", true)
		w.Header().Set("Content-Type", "text/html")
		component.Render(r.Context(), w)
		return
	}

	// Write to .env file
	if err := writeEnvFile(config); err != nil {
		log.Printf("Failed to write .env file: %v", err)
		component := views.ConfigEditor(config, fmt.Sprintf("Failed to save configuration: %v", err), true)
		w.Header().Set("Content-Type", "text/html")
		component.Render(r.Context(), w)
		return
	}

	log.Println("✅ Configuration saved successfully to .env file")
	log.Println("⚠️  Please restart the application for changes to take effect")

	// Show success message
	successMsg := "✅ Configuration saved successfully! Restart the application (Ctrl+C then ./oidctest) for changes to take effect, then visit http://localhost:3000"
	component := views.ConfigEditor(config, successMsg, false)
	w.Header().Set("Content-Type", "text/html")
	component.Render(r.Context(), w)
}

// readEnvFile reads the current .env file and returns a map of key-value pairs
func readEnvFile() map[string]string {
	config := make(map[string]string)

	file, err := os.Open(".env")
	if err != nil {
		// If .env doesn't exist, return defaults
		log.Printf("Could not read .env file: %v (will use defaults)", err)
		return getDefaultConfig()
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse key=value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			// Remove quotes if present
			value = strings.Trim(value, "\"'")
			config[key] = value
		}
	}

	// Merge with defaults for any missing values
	defaults := getDefaultConfig()
	for k, v := range defaults {
		if _, exists := config[k]; !exists {
			config[k] = v
		}
	}

	return config
}

// writeEnvFile writes the configuration to the .env file
func writeEnvFile(config map[string]string) error {
	// Create backup of existing .env file
	if _, err := os.Stat(".env"); err == nil {
		if err := os.Rename(".env", ".env.backup"); err != nil {
			log.Printf("Warning: Could not create backup of .env file: %v", err)
		} else {
			log.Println("Created backup: .env.backup")
		}
	}

	file, err := os.Create(".env")
	if err != nil {
		return fmt.Errorf("failed to create .env file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	// Write header comment
	fmt.Fprintln(writer, "# OIDC Configuration")
	fmt.Fprintln(writer, "# Generated by OIDC Test Application")
	fmt.Fprintln(writer, "")

	// Write server configuration
	fmt.Fprintln(writer, "# Server Configuration")
	if port, ok := config["PORT"]; ok && port != "" {
		fmt.Fprintf(writer, "PORT=%s\n", port)
	}
	fmt.Fprintln(writer, "")

	// Write OIDC configuration
	fmt.Fprintln(writer, "# OIDC Provider Configuration")
	orderedKeys := []string{
		"OIDC_ISSUER",
		"OIDC_CLIENT_ID",
		"OIDC_CLIENT_SECRET",
		"OIDC_REDIRECT_URI",
		"OIDC_SCOPES",
	}

	for _, key := range orderedKeys {
		if value, ok := config[key]; ok && value != "" {
			fmt.Fprintf(writer, "%s=%s\n", key, value)
		}
	}
	fmt.Fprintln(writer, "")

	// Write session configuration
	fmt.Fprintln(writer, "# Session Configuration")
	if secret, ok := config["SESSION_SECRET"]; ok && secret != "" {
		fmt.Fprintf(writer, "SESSION_SECRET=%s\n", secret)
	}
	if maxAge, ok := config["SESSION_MAX_AGE"]; ok && maxAge != "" {
		fmt.Fprintf(writer, "SESSION_MAX_AGE=%s\n", maxAge)
	}

	return writer.Flush()
}

// getDefaultConfig returns default configuration values
func getDefaultConfig() map[string]string {
	return map[string]string{
		"OIDC_ISSUER":        "http://localhost:5556/dex",
		"OIDC_CLIENT_ID":     "your-client-id-here",
		"OIDC_CLIENT_SECRET": "your-client-secret-here",
		"OIDC_REDIRECT_URI":  "http://localhost:3000/auth/callback",
		"OIDC_SCOPES":        "openid profile email",
		"SESSION_SECRET":     "change-this-to-a-random-32-character-secret",
		"SESSION_MAX_AGE":    "86400",
		"PORT":               "3000",
	}
}
