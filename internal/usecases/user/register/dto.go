package register

type input struct{ Email, Password string }
type output struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
