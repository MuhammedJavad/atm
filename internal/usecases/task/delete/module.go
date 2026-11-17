package delete

import "net/http"

// Module constructs the use case and its HTTP handler explicitly.
func Module(params Params) http.HandlerFunc {
	return NewHandler(NewUseCase(params))
}
