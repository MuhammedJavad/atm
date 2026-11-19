package public

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
)

// Start builds the HTTP delivery layer and starts listening before it returns.
func Start(ctx context.Context, p Params) (*Server, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	server := newServer(p)

	var listen net.ListenConfig
	listener, err := listen.Listen(ctx, "tcp", p.Config.Serve.Address())
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	go func() {
		if err := server.http.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			p.Logger.Error("HTTP server stopped unexpectedly", "error", err)
			server.errors <- err
		}
	}()

	p.Logger.Info("HTTP server started", "component", "server", "address", listener.Addr().String())
	return server, nil
}
