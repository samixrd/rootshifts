package amino

import (
	"fmt"
	"strconv"
	"strings"
)

// ObjectID represents a parsed Gno persisted object identifier (<40-hex-pkg-id>:<uint64-num>).
type ObjectID struct {
	PkgID string `json:"pkg_id"`
	Num   uint64 `json:"num"`
	Raw   string `json:"raw"`
}

// String returns the canonical lowercase "<pkg_id>:<num>" representation.
func (o ObjectID) String() string {
	return fmt.Sprintf("%s:%d", o.PkgID, o.Num)
}

// ParseObjectID parses and validates a Gno ObjectID string.
func ParseObjectID(raw string) (ObjectID, error) {
	parts := strings.Split(raw, ":")
	if len(parts) != 2 {
		return ObjectID{}, &DecodeError{
			Kind:    KindInvalidObjectID,
			Message: fmt.Sprintf("expected <pkg_id>:<num>, got %q", raw),
			Err:     ErrInvalidObjectID,
		}
	}
	pkgID := strings.ToLower(parts[0])
	if len(pkgID) != 40 || !isHexLower(pkgID) {
		return ObjectID{}, &DecodeError{
			Kind:    KindInvalidObjectID,
			Message: fmt.Sprintf("invalid 40-hex package ID in %q", raw),
			Err:     ErrInvalidObjectID,
		}
	}
	num, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		return ObjectID{}, &DecodeError{
			Kind:    KindInvalidObjectID,
			Message: fmt.Sprintf("invalid object number in %q: %v", raw, err),
			Err:     ErrInvalidObjectID,
		}
	}
	return ObjectID{
		PkgID: pkgID,
		Num:   num,
		Raw:   raw,
	}, nil
}

func isHexLower(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}
