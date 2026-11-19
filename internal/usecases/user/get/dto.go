package get

type input struct {
	UserID string `json:"-"`
}
type output struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
