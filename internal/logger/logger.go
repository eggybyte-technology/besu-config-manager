package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"time"
)

// LogLevel defines the level of logging
type LogLevel int

const (
	// LevelDebug is for verbose debugging information
	LevelDebug LogLevel = iota
	// LevelInfo is for informational messages
	LevelInfo
	// LevelWarn is for warnings that can be recovered from
	LevelWarn
	// LevelError is for errors that should be addressed
	LevelError
	// LevelFatal is for errors that cause the application to exit
	LevelFatal
)

// LogFormat defines the format of the log output
type LogFormat string

const (
	// FormatText is for human-readable text logging
	FormatText LogFormat = "text"
	// FormatJSON is for structured JSON logging
	FormatJSON LogFormat = "json"
)

// Color codes for logging levels
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[0;31m"
	ColorGreen  = "\033[0;32m"
	ColorYellow = "\033[1;33m"
	ColorBlue   = "\033[0;34m"
	ColorPurple = "\033[0;35m"
)

// Logger is a simple leveled logger
type Logger struct {
	level  LogLevel
	format LogFormat
	logger *log.Logger
}

// NewLogger creates a new logger with a given level
func NewLogger(level LogLevel, format LogFormat) *Logger {
	return &Logger{
		level:  level,
		format: format,
		logger: log.New(os.Stdout, "", 0), // Remove default flags
	}
}

// GetLogLevelFromString parses a log level string and returns the LogLevel
func GetLogLevelFromString(levelStr string) LogLevel {
	switch strings.ToLower(levelStr) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	case "fatal":
		return LevelFatal
	default:
		return LevelInfo
	}
}

// GetLogFormatFromString parses a log format string and returns the LogFormat
func GetLogFormatFromString(formatStr string) LogFormat {
	switch strings.ToLower(formatStr) {
	case "json":
		return FormatJSON
	case "text":
		fallthrough
	default:
		return FormatText
	}
}

// SetLevel sets the logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// SetFormat sets the logging format
func (l *Logger) SetFormat(format LogFormat) {
	l.format = format
}

// Debug logs a debug message
func (l *Logger) Debug(format string, v ...interface{}) {
	if l.level <= LevelDebug {
		l.log(LevelDebug, format, v...)
	}
}

// Info logs an informational message
func (l *Logger) Info(format string, v ...interface{}) {
	if l.level <= LevelInfo {
		l.log(LevelInfo, format, v...)
	}
}

// Warn logs a warning message
func (l *Logger) Warn(format string, v ...interface{}) {
	if l.level <= LevelWarn {
		l.log(LevelWarn, format, v...)
	}
}

// Error logs an error message
func (l *Logger) Error(format string, v ...interface{}) {
	if l.level <= LevelError {
		l.log(LevelError, format, v...)
	}
}

// Fatal logs a fatal message and exits
func (l *Logger) Fatal(format string, v ...interface{}) {
	if l.level <= LevelFatal {
		l.log(LevelFatal, format, v...)
		os.Exit(1)
	}
}

// log prints the log message with color
func (l *Logger) log(level LogLevel, format string, v ...interface{}) {
	if l.format == FormatJSON {
		l.logJSON(level, format, v...)
	} else {
		l.logText(level, format, v...)
	}
}

// logText prints the log message in human-readable text format
func (l *Logger) logText(level LogLevel, format string, v ...interface{}) {
	var color string
	var levelStr string

	switch level {
	case LevelDebug:
		color = ColorBlue
		levelStr = "DEBUG"
	case LevelInfo:
		color = ColorGreen
		levelStr = "INFO"
	case LevelWarn:
		color = ColorYellow
		levelStr = "WARN"
	case LevelError:
		color = ColorRed
		levelStr = "ERROR"
	case LevelFatal:
		color = ColorPurple
		levelStr = "FATAL"
	}

	timestamp := time.Now().Format(time.RFC3339)
	message := fmt.Sprintf(format, v...)
	l.logger.Printf("%s %s[%s]%s %s\n", timestamp, color, levelStr, ColorReset, message)
}

// logJSON prints the log message in structured JSON format
func (l *Logger) logJSON(level LogLevel, format string, v ...interface{}) {
	levelStr := ""
	switch level {
	case LevelDebug:
		levelStr = "DEBUG"
	case LevelInfo:
		levelStr = "INFO"
	case LevelWarn:
		levelStr = "WARN"
	case LevelError:
		levelStr = "ERROR"
	case LevelFatal:
		levelStr = "FATAL"
	}

	logEntry := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"level":     levelStr,
		"message":   fmt.Sprintf(format, v...),
	}

	// Add caller info for debug and error levels
	if level == LevelDebug || level == LevelError || level == LevelFatal {
		pc, file, line, ok := runtime.Caller(3) // 3 steps up the call stack
		if ok {
			logEntry["caller"] = fmt.Sprintf("%s:%d", runtime.FuncForPC(pc).Name(), line)
			logEntry["file"] = file
		}
	}

	jsonBytes, err := json.Marshal(logEntry)
	if err != nil {
		l.logger.Printf("{\"level\":\"ERROR\", \"message\":\"failed to marshal log entry: %v\"}", err)
		return
	}

	l.logger.Println(string(jsonBytes))
}

// Global logger instance
var Log = NewLogger(LevelInfo, FormatText)

// Init initializes the global logger with a level from string
func Init(levelStr, formatStr string) {
	level := GetLogLevelFromString(levelStr)
	format := GetLogFormatFromString(formatStr)
	Log.SetLevel(level)
	Log.SetFormat(format)
}
