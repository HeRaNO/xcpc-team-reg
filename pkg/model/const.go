package model

const (
	// User names and passwords are counted in Unicode code points.
	MaxUserNameLength = 50
	MaxPasswordLength = 64

	// RFC 5321 section 4.5.3.1 allows 256 octets including the angle brackets.
	MaxEmailBytes          = 254
	MaxEmailLocalPartBytes = 64
	MaxDomainLabelBytes    = 63 // RFC 1035 section 2.3.4
)
