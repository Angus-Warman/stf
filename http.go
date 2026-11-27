package stf

import (
	"encoding/json/v2"
	"net/http"
	"strconv"
)

func HTTPJSON(w http.ResponseWriter, payload any) error {
	payloadBytes, err := json.Marshal(payload)

	if err != nil {
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(payloadBytes)))
	w.WriteHeader(http.StatusOK)

	_, err = w.Write(payloadBytes)
	return err
}

func HTTPString(w http.ResponseWriter, payload string) error {
	payloadBytes := []byte(payload)

	w.Header().Set("Content-Type", "text/plain charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(payloadBytes)))
	w.WriteHeader(http.StatusOK)

	_, err := w.Write(payloadBytes)
	return err
}

func HTTPUserError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), 400)
}

func HTTPServerError(w http.ResponseWriter, err error) {
	http.Error(w, err.Error(), 500)
}
