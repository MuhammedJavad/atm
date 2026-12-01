package get

type Input struct {
	UserID string `json:"-"`
}
type Output struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
