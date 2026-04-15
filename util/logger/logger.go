package logger

import (
	"fmt"
	"log"
)

// logError create logs in standard format:
// level=error source=checkout action=create_order failed to get store err=any error
func Error(source, action, message string, err error) {
	msg := fmt.Sprintf("level=error source=%s action=%s %s, err=%v", source, action, message, err)
	log.Println(msg)
}
