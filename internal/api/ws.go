package api

import "net/http"

func (r *Router) websocketAgent(w http.ResponseWriter, req *http.Request) {
	http.Error(w, "WebSocket not yet implemented", http.StatusNotImplemented)
}

func (r *Router) websocketTask(w http.ResponseWriter, req *http.Request) {
	http.Error(w, "WebSocket not yet implemented", http.StatusNotImplemented)
}

func (r *Router) websocketAnimation(w http.ResponseWriter, req *http.Request) {
	http.Error(w, "WebSocket not yet implemented", http.StatusNotImplemented)
}
