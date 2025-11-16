package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Mode string

const (
	ModeDev  Mode = "development"
	ModeProd Mode = "production"
)

type Logger struct {
	mode   Mode
	logger *log.Logger
}

var (
	// ANSI color codes
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorGray    = "\033[90m"
	colorWhite   = "\033[97m"
	colorBold    = "\033[1m"
)

func New(mode Mode) *Logger {
	return &Logger{
		mode:   mode,
		logger: log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(msg string) {
	if l.mode == ModeDev {
		l.logger.Printf("%s[INFO]%s %s", colorBlue, colorReset, msg)
	} else {
		l.logStructured("INFO", msg, nil)
	}
}

func (l *Logger) Error(msg string, err error) {
	if l.mode == ModeDev {
		l.logger.Printf("%s[ERROR]%s %s: %v", colorRed, colorReset, msg, err)
	} else {
		l.logStructured("ERROR", msg, map[string]interface{}{
			"error": err.Error(),
		})
	}
}

func (l *Logger) Warn(msg string) {
	if l.mode == ModeDev {
		l.logger.Printf("%s[WARN]%s %s", colorYellow, colorReset, msg)
	} else {
		l.logStructured("WARN", msg, nil)
	}
}

func (l *Logger) Query(queryData map[string]interface{}) {
	if l.mode == ModeDev {
		l.logQueryDev(queryData)
	} else {
		l.logQueryProd(queryData)
	}
}

func (l *Logger) logQueryDev(data map[string]interface{}) {
	query := data["query"].(string)
	queryType := data["type"].(string)
	fingerprint := data["fingerprint"].(string)

	// Color based on query type
	typeColor := colorCyan
	switch queryType {
	case "SELECT":
		typeColor = colorGreen
	case "INSERT":
		typeColor = colorBlue
	case "UPDATE":
		typeColor = colorYellow
	case "DELETE":
		typeColor = colorRed
	case "CREATE TABLE", "DROP", "ALTER TABLE":
		typeColor = colorMagenta
	}

	// Build the log line
	var sb strings.Builder

	// Timestamp
	sb.WriteString(colorGray)
	sb.WriteString(time.Now().Format("15:04:05.000"))
	sb.WriteString(colorReset)
	sb.WriteString(" ")

	// Query type
	sb.WriteString(typeColor)
	sb.WriteString(colorBold)
	sb.WriteString(fmt.Sprintf("%-12s", queryType))
	sb.WriteString(colorReset)
	sb.WriteString(" ")

	// Query
	sb.WriteString(colorWhite)
	sb.WriteString(query)
	sb.WriteString(colorReset)

	// Tables (if present)
	if tables, ok := data["tables"]; ok {
		tableList := tables.([]string)
		if len(tableList) > 0 {
			sb.WriteString("\n")
			sb.WriteString(colorGray)
			sb.WriteString(fmt.Sprintf("             └─ tables: %v", tableList))
			sb.WriteString(colorReset)
		}
	}

	// Fingerprint
	sb.WriteString("\n")
	sb.WriteString(colorGray)
	sb.WriteString(fmt.Sprintf("             └─ fingerprint: %s", fingerprint[:16]))
	sb.WriteString(colorReset)

	l.logger.Println(sb.String())
}

func (l *Logger) logQueryProd(data map[string]interface{}) {
	logEntry := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     "INFO",
		"type":      "query",
		"data":      data,
	}

	jsonData, _ := json.Marshal(logEntry)
	l.logger.Println(string(jsonData))
}

func (l *Logger) logStructured(level, msg string, extra map[string]interface{}) {
	logEntry := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     level,
		"message":   msg,
	}

	for k, v := range extra {
		logEntry[k] = v
	}

	jsonData, _ := json.Marshal(logEntry)
	l.logger.Println(string(jsonData))
}
