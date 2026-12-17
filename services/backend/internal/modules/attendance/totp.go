// Package attendance implements Phase F QR protocol and attendance endpoints (DEC-04, DEC-07).
package attendance

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// TOTPVersion is the version prefix of the custom HMAC-SHA256 QR protocol.
	TOTPVersion = "v1"
	// HMACTruncationLength is the Base64URL character length of the truncated signature.
	HMACTruncationLength = 16
	// DefaultTOTPWindowSeconds is the approved 30-second rotation window (DEC-04).
	DefaultTOTPWindowSeconds = 30
)

// Epoch computes the floor integer window epoch for now under windowSeconds.
func Epoch(now time.Time, windowSeconds int) int64 {
	if windowSeconds <= 0 {
		windowSeconds = DefaultTOTPWindowSeconds
	}
	return now.Unix() / int64(windowSeconds)
}

// GenerateSignature computes the 16-character Base64URL HMAC-SHA256 signature for
// "v1:<sessionId>:<epoch>" using the UTF-8 bytes of qrSecret (matching Node crypto.createHmac).
func GenerateSignature(sessionID uuid.UUID, epoch int64, qrSecret string) string {
	input := fmt.Sprintf("%s:%s:%d", TOTPVersion, sessionID.String(), epoch)
	mac := hmac.New(sha256.New, []byte(qrSecret))
	_, _ = mac.Write([]byte(input))
	encoded := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if len(encoded) > HMACTruncationLength {
		return encoded[:HMACTruncationLength]
	}
	return encoded
}

// GenerateQRPayload returns the v1:<sessionId>:<signature> QR payload and the end of the current window.
func GenerateQRPayload(sessionID uuid.UUID, qrSecret string, now time.Time, windowSeconds int) (string, time.Time) {
	if windowSeconds <= 0 {
		windowSeconds = DefaultTOTPWindowSeconds
	}
	epoch := Epoch(now, windowSeconds)
	sig := GenerateSignature(sessionID, epoch, qrSecret)
	payload := fmt.Sprintf("%s:%s:%s", TOTPVersion, sessionID.String(), sig)
	expiresAt := time.Unix((epoch+1)*int64(windowSeconds), 0).UTC()
	return payload, expiresAt
}

// VerifyQRPayload validates payload against sessionID and qrSecret using constant-time comparison.
// Per DEC-04, only [currentEpoch, currentEpoch - 1] are accepted; future epochs are rejected.
func VerifyQRPayload(sessionID uuid.UUID, payload, qrSecret string, now time.Time, windowSeconds int) bool {
	if qrSecret == "" || payload == "" {
		return false
	}
	expectedPrefix := TOTPVersion + ":" + sessionID.String() + ":"
	if !strings.HasPrefix(payload, expectedPrefix) {
		return false
	}
	parts := strings.Split(payload, ":")
	if len(parts) != 3 {
		return false
	}
	extractedSig := parts[2]
	if len(extractedSig) != HMACTruncationLength {
		return false
	}

	currentEpoch := Epoch(now, windowSeconds)
	for _, epoch := range []int64{currentEpoch, currentEpoch - 1} {
		expectedSig := GenerateSignature(sessionID, epoch, qrSecret)
		if subtle.ConstantTimeCompare([]byte(extractedSig), []byte(expectedSig)) == 1 {
			return true
		}
	}
	return false
}
