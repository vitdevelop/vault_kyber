package server

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func proxyRequest(host string, w http.ResponseWriter, r *http.Request, body []byte) {
	var err error
	defer func() {
		if err != nil {
			fmt.Println(err)
			w.WriteHeader(http.StatusInternalServerError)
		}
	}()

	proxyURL, err := url.JoinPath(host, r.URL.Path)
	if err != nil {
		return
	}

	req, err := http.NewRequest(r.Method, proxyURL, bytes.NewReader(body))
	if err != nil {
		return
	}

	req.Header = r.Header.Clone()

	client := http.DefaultClient
	resp, err := client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	for k, vv := range resp.Header {
		for _, v := range vv {
			w.Header().Set(k, v)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
