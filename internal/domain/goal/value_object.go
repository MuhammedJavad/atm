package goal

type Type string

const (
	Year  Type = "year"
	Month Type = "month"
)

func ParseType(value string) (Type, error) {
	switch Type(value) {
	case Year:
		return Year, nil
	case Month:
		return Month, nil
	default:
		return "", ErrInvalidType
	}
}
