package delete

import "net/http"

// Module constructs the use case and exposes its HTTP handler.
func Module(params Params) http.HandlerFunc {
	useCase := &useCase{
		Goals:  params.Goals,
		Logger: params.Logger,
	}
	return useCase.handler
}
