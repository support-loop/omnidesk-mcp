package tool

// Detail levels accepted by tools that expose Concise/Detailed outputs.
const (
	DetailConcise  = "concise"
	DetailDetailed = "detailed"
)

// ValidateDetail rejects unknown detail values before any HTTP call.
// nil means absent and defaults to concise.
func ValidateDetail(detail *string) string {
	if detail == nil {
		return ""
	}

	switch *detail {
	case "", DetailConcise, DetailDetailed:
		return ""
	default:
		return "detail must be concise or detailed"
	}
}

// IsDetailed reports whether the caller asked for the detailed shape.
func IsDetailed(detail *string) bool {
	return detail != nil && *detail == DetailDetailed
}
