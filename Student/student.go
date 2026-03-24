package student

import (
	"log/slog"
	"net/http"
)

func Getrequest(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("Welcome to students"))
	if err != nil {
		slog.Error("Error:", slog.String("-", err.Error()))
	}
}
