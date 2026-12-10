package tool

// Detail levels accepted by tools that expose Concise/Detailed outputs.
const (
	DetailConcise  = "concise"
	DetailDetailed = "detailed"
)

// IsDetailed reports whether the caller asked for the detailed shape.
func IsDetailed(detail *string) bool {
	return detail != nil && *detail == DetailDetailed
}
