package utils

import (
	"fmt"
	"strings"
	"time"
)

type Timer struct {
	Start time.Time
	End   time.Time
}

// Sets the start time to now
func (this *Timer) Set() {
	this.Start = time.Now()
}
func (this *Timer) Stop() {
	this.End = time.Now()
}

func (this *Timer) Duration() time.Duration {
	return this.End.Sub(this.Start)
}

func (this *Timer) String() string {
	return this.Duration().Round(time.Nanosecond).String()
}

func LogTime(msg string, t time.Duration, suffix ...string) {
	fmt.Printf("%s: %v\n%s", msg, t.Round(time.Nanosecond), strings.Join(suffix, ""))
}

// Deprecated, use [Timer] and [LogTime]
func Track(msg string) (string, time.Time) {
	return msg, time.Now()
}

// Deprecated, use [Timer] and [LogTime]
func Duration(msg string, start time.Time, suffix ...string) {
	var t = time.Since(start)
	LogTime(msg, t.Round(time.Nanosecond), suffix...)
	// fmt.Printf("%s: %v\n%s", msg, t.Round(time.Nanosecond), strings.Join(suffix, ""))
}
