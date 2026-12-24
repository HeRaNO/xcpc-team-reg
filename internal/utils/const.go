package utils

const (
	sigma = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// OWASP Password Storage Cheat Sheet, PBKDF2-HMAC-SHA512.
	passwordIterations = 220_000
	passwordSaltSize   = 16
	passwordKeySize    = 32
)
