package components

import (
	"fmt"
	"time"
)

func formatLongDate(t time.Time) string {
	return t.Format("January 2, 2006")
}

func formatShortDate(t time.Time) string {
	return t.Format("02 Jan 2006")
}

func formatWordCount(n int) string {
	return fmt.Sprintf("%dW", n)
}
