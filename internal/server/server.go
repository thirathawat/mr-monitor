// Package server answers the JSON API and delivers the built web client. It owns
// routes, status codes and the JSON that the client receives.
package server

import (
	"errors"
	"net"
	"net/http"
	"net/url"
)

var (
	// errNotFound tells that there is nothing at the address of a request.
	errNotFound = errors.New("not found")
	// errRequestInvalid tells that a request lacks something or cannot be read.
	errRequestInvalid = errors.New("request is invalid")
	// errCrossSite tells that another site sent a request that changes something.
	errCrossSite = errors.New("request comes from another site")
	// errForeignHost tells that a request names another machine than this one.
	errForeignHost = errors.New("request is not for this machine")
)

// Config is what a server works with.
type Config struct {
	Desk       desk
	Deliveries deliveryReporter
	Flow       flowReporter
	// WebDir is the folder of the built client.
	WebDir string
}

// New returns the handler of every request to the app.
func New(config Config) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", webHandler(config.WebDir))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	unknown := handlerFunc(func(http.ResponseWriter, *http.Request) error { return errNotFound })
	mux.Handle("/api", unknown)
	mux.Handle("/api/", unknown)

	addQueueRoutes(mux, config.Desk)
	addMarkRoutes(mux, config.Desk)
	addDeliveryRoute(mux, config.Deliveries)
	addFlowRoute(mux, config.Flow)

	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(handlerFunc(func(http.ResponseWriter, *http.Request) error { return errCrossSite }))
	return requireLocalHost(protection.Handler(mux))
}

// requireLocalHost refuses requests under a name that is not one of this machine.
// The app has no sign-in, so this keeps out a site that points its own name here
// to read the answers in a browser.
func requireLocalHost(next http.Handler) http.Handler {
	return handlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		if !isLocalHost(r.Host) {
			return errForeignHost
		}
		next.ServeHTTP(w, r)
		return nil
	})
}

// isLocalHost reports whether host, with or without a port, is localhost or a
// loopback address.
func isLocalHost(host string) bool {
	name := (&url.URL{Host: host}).Hostname()
	return name == "localhost" || net.ParseIP(name).IsLoopback()
}
