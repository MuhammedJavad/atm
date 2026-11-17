package list

import "net/http"

// Module constructs the use case and exposes its HTTP handler.
func Module(params Params) http.HandlerFunc {
	useCase := &useCase{
		Tasks: params.Tasks,
	}
	return useCase.handler
}
