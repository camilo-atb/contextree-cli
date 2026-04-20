package ai

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

const (
	maxAIAttempts        = 3
	defaultRetryDelay    = 30 * time.Second
	timeoutBackoffBase   = 2 * time.Second
	maxRetryDelayCeiling = 60 * time.Second
)

var retryDelayRe = regexp.MustCompile(`(?i)retrydelay[^0-9]*([0-9]+(?:\.[0-9]+)?(?:ms|s|m|h))`)

func withAIRetry(operation func() (string, error)) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAIAttempts; attempt++ {
		result, err := operation()
		if err == nil {
			return result, nil
		}

		lastErr = err
		if attempt == maxAIAttempts {
			break
		}

		shouldRetry, wait := classifyAIRetry(err, attempt)
		if !shouldRetry {
			break
		}

		if wait > maxRetryDelayCeiling {
			wait = maxRetryDelayCeiling
		}

		if isRateLimitError(err) {
			fmt.Printf("AI rate limit detected, waiting %s before retry %d/%d\n", wait, attempt+1, maxAIAttempts)
		} else {
			fmt.Printf("AI retry %d/%d after error: %v. Waiting %s\n", attempt+1, maxAIAttempts, err, wait)
		}
		time.Sleep(wait)
	}

	return "", lastErr
}

func classifyAIRetry(err error, attempt int) (bool, time.Duration) {
	if err == nil {
		return false, 0
	}

	if isRateLimitError(err) {
		return true, extractRetryDelay(err)
	}

	if isTimeoutError(err) || isServiceUnavailableError(err) {
		return true, timeoutBackoffBase * time.Duration(1<<(attempt-1))
	}

	return false, 0
}

func isRateLimitError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") || strings.Contains(msg, "rate limit") || strings.Contains(msg, "resource_exhausted") || strings.Contains(msg, "quota")
}

func isServiceUnavailableError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "503") || strings.Contains(msg, "service unavailable") || strings.Contains(msg, "unavailable")
}

func isTimeoutError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "deadline exceeded") || strings.Contains(msg, "timeout") || strings.Contains(msg, "i/o timeout")
}

func extractRetryDelay(err error) time.Duration {
	msg := err.Error()
	if matches := retryDelayRe.FindStringSubmatch(msg); len(matches) == 2 {
		if d, parseErr := time.ParseDuration(matches[1]); parseErr == nil {
			return d
		}
	}

	return defaultRetryDelay
}
