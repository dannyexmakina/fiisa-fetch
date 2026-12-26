package main

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func fetch(r request, dir string, timeout time.Duration) error {
	httpRequest, err := newHTTPRequest(r)
	if err != nil {
		return err
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableCompression = true
	defer transport.CloseIdleConnections()
	if r.Cert != nil {
		certificate, err := tls.LoadX509KeyPair(r.Cert.CertFile, r.Cert.KeyFile)
		if err != nil {
			return err
		}
		if transport.TLSClientConfig == nil {
			transport.TLSClientConfig = &tls.Config{}
		}
		transport.TLSClientConfig.Certificates = []tls.Certificate{certificate}
	}
	client := &http.Client{Transport: transport, Timeout: timeout}
	response, err := client.Do(httpRequest)
	if err != nil {
		var urlError *url.Error
		if errors.As(err, &urlError) {
			return urlError.Err
		}
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("%w: %s", errors.New(MessageUnexpectedStatus), response.Status)
	}
	content, err := responseContent(response, r.response)
	if err != nil {
		return err
	}
	return save(content, filepath.Join(dir, r.fileName))
}

func responseContent(response *http.Response, target string) (io.Reader, error) {
	if target == responseBody {
		return decodedBody(response)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "%s %s\r\n", response.Proto, response.Status)
	response.Header.Write(&out)
	return &out, nil
}

func decodedBody(response *http.Response) (io.Reader, error) {
	encoding := strings.Join(response.Header.Values("Content-Encoding"), ", ")
	switch strings.ToLower(encoding) {
	case "", "identity":
		return response.Body, nil
	case "gzip", "x-gzip":
		reader, err := gzip.NewReader(response.Body)
		if err == io.EOF {
			return http.NoBody, nil
		}
		return reader, err
	}
	return nil, fmt.Errorf("%w: %s", errors.New(MessageUnsupportedEncoding), encoding)
}

func newHTTPRequest(r request) (*http.Request, error) {
	u := *r.url
	params := url.Values{}
	for name, value := range r.Params {
		params.Set(name, value)
	}
	var body io.Reader
	if len(params) > 0 {
		if r.method == http.MethodPost {
			body = strings.NewReader(params.Encode())
		} else {
			if u.RawQuery != "" {
				u.RawQuery += "&"
			}
			u.RawQuery += params.Encode()
		}
	}
	httpRequest, err := http.NewRequest(r.method, u.String(), body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		httpRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for name, value := range r.Headers {
		if strings.EqualFold(name, "Host") {
			httpRequest.Host = value
			continue
		}
		httpRequest.Header.Set(name, value)
	}
	for name, value := range r.Cookies {
		httpRequest.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if r.Basic != nil {
		httpRequest.SetBasicAuth(r.Basic.Username, r.Basic.Password)
	}
	return httpRequest, nil
}

func save(content io.Reader, file string) error {
	temp := filepath.Join(filepath.Dir(file), tempFileName(filepath.Base(file)))
	f, err := os.Create(temp)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, content)
	if closeError := f.Close(); err == nil {
		err = closeError
	}
	if err == nil {
		err = os.Rename(temp, file)
	}
	if err != nil {
		os.Remove(temp)
	}
	return err
}
