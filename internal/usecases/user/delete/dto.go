package remove

type input struct {
	UserID   string `json:"-"`
	Password string
}
type output struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
