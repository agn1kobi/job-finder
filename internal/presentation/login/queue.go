package login

import (
	"net/http"
	"time"
)

const (
	signatureHeader = "X-Queue-Signature"
	forQueue        = "queue"
	// The queue keeps trying for some hours when something is down.
	signatureTime = 24 * time.Hour
)

// SignForQueue lets a request to this path in without a sign-in. Only this app can make the signature.
func (config Config) SignForQueue(path string) (header, value string, err error) {
	value, err = seal(config.Key, sealed{Purpose: forQueue, Expires: time.Now().Add(signatureTime), Values: []string{path}})
	return signatureHeader, value, err
}

func (g *Guard) onlyQueue(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values, ok := open(g.config.Key, forQueue, r.Header.Get(signatureHeader), g.now())
		if !ok || len(values) != 1 || values[0] != r.URL.Path {
			http.Error(w, "Only the queue of this app can ask this.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
