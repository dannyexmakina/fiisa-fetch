package main

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testRequest(t *testing.T, c requestConfig) request {
	t.Helper()
	r, err := newRequest(c, responseBody)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNewHTTPRequestGet(t *testing.T) {
	r, err := newHTTPRequest(testRequest(t, requestConfig{
		URL:     "https://example.com/a?x=1",
		Params:  map[string]string{"y": "a b"},
		Headers: map[string]string{"Authorization": "Bearer token123", "host": "other"},
		Cookies: map[string]string{"sessionid": "abc123"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	if r.URL.RawQuery != "x=1&y=a+b" || r.Header.Get("Authorization") != "Bearer token123" || r.Host != "other" || r.Header.Get("Cookie") != "sessionid=abc123" {
		t.Errorf("request = %+v", r)
	}
}

func TestNewHTTPRequestPost(t *testing.T) {
	r, err := newHTTPRequest(testRequest(t, requestConfig{
		URL:    "https://example.com/a",
		Method: "post",
		Params: map[string]string{"b": "2", "a": "1"},
		Basic:  &basicConfig{Username: "user1", Password: "pass1"},
	}))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(r.Body)
	username, password, _ := r.BasicAuth()
	if string(body) != "a=1&b=2" || r.Header.Get("Content-Type") != "application/x-www-form-urlencoded" || username != "user1" || password != "pass1" {
		t.Errorf("body = %s, request = %+v", body, r)
	}
}

func TestFetchFailureKeepsFile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "partial")
	}))
	defer server.Close()
	dir := t.TempDir()
	r := testRequest(t, requestConfig{URL: server.URL + "/a"})
	file := filepath.Join(dir, r.fileName)
	writeFile(t, file, "old")
	if err := fetch(r, dir, 0); err == nil {
		t.Fatal("no error")
	}
	content, _ := os.ReadFile(file)
	entries, _ := os.ReadDir(dir)
	if string(content) != "old" || len(entries) != 1 {
		t.Errorf("content = %s, entries = %v", content, entries)
	}
}

func TestFetchTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	if err := fetch(testRequest(t, requestConfig{URL: server.URL + "/a"}), t.TempDir(), 50*time.Millisecond); err == nil {
		t.Fatal("no error")
	}
}

func TestFetchSendsCertificate(t *testing.T) {
	received := make(chan int, 1)
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.TLS = &tls.Config{ClientAuth: tls.RequestClientCert}
	server.StartTLS()
	defer server.Close()
	certFile, keyFile := writeCertificate(t, server.TLS.Certificates[0])
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- len(r.TLS.PeerCertificates)
	})
	previous := http.DefaultTransport
	http.DefaultTransport = server.Client().Transport
	defer func() { http.DefaultTransport = previous }()
	if err := fetch(testRequest(t, requestConfig{URL: server.URL + "/a", Cert: &certConfig{CertFile: certFile, KeyFile: keyFile}}), t.TempDir(), 0); err != nil {
		t.Fatal(err)
	}
	if n := <-received; n != 1 {
		t.Errorf("certificates = %d", n)
	}
}

func TestFetchCertificateNotFound(t *testing.T) {
	err := fetch(testRequest(t, requestConfig{URL: "https://127.0.0.1/a", Cert: &certConfig{CertFile: "none.pem", KeyFile: "none.key"}}), t.TempDir(), 0)
	if err == nil || !strings.Contains(err.Error(), "none.pem") {
		t.Errorf("err = %v", err)
	}
}

func writeCertificate(t *testing.T, certificate tls.Certificate) (string, string) {
	t.Helper()
	key, err := x509.MarshalPKCS8PrivateKey(certificate.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	writeFile(t, certFile, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Certificate[0]})))
	writeFile(t, keyFile, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})))
	return certFile, keyFile
}

func TestFetchResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header()["Date"] = nil
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Add("X-A", "1")
		w.Header().Add("X-A", "2")
		io.WriteString(w, "body")
	}))
	defer server.Close()
	const header = "HTTP/1.1 200 OK\r\nContent-Length: 4\r\nContent-Type: text/plain\r\nX-A: 1\r\nX-A: 2\r\n"
	for response, want := range map[string]string{"": "body", responseBody: "body", responseHeader: header} {
		t.Run(response, func(t *testing.T) {
			dir := t.TempDir()
			r := testRequest(t, requestConfig{URL: server.URL + "/a", Response: response})
			if err := fetch(r, dir, 0); err != nil {
				t.Fatal(err)
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != 1 {
				t.Errorf("entries = %v", entries)
			}
			if content, err := os.ReadFile(filepath.Join(dir, r.fileName)); err != nil || string(content) != want {
				t.Errorf("content = %q, err = %v", content, err)
			}
		})
	}
}

func TestFetchContentEncoding(t *testing.T) {
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	io.WriteString(writer, "body")
	writer.Close()
	compressed := buffer.String()
	for name, c := range map[string]struct {
		encoding, body, response, want, message string
	}{
		"none":        {"", compressed, responseBody, compressed, ""},
		"identity":    {"identity", "body", responseBody, "body", ""},
		"gzip":        {"gzip", compressed, responseBody, "body", ""},
		"x-gzip":      {"X-GZIP", compressed, responseBody, "body", ""},
		"gzip empty":  {"gzip", "", responseBody, "", ""},
		"gzip broken": {"gzip", compressed[:len(compressed)-4], responseBody, "", "EOF"},
		"not gzip":    {"gzip", "a plain text body", responseBody, "", "gzip"},
		"br":          {"br", "x", responseBody, "", MessageUnsupportedEncoding + ": br"},
		"multiple":    {"gzip, br", "x", responseBody, "", MessageUnsupportedEncoding + ": gzip, br"},
		"br header":   {"br", "x", responseHeader, "Content-Encoding: br", ""},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Accept-Encoding") != "" {
					t.Errorf("Accept-Encoding = %s", r.Header.Get("Accept-Encoding"))
				}
				if c.encoding != "" {
					w.Header().Set("Content-Encoding", c.encoding)
				}
				io.WriteString(w, c.body)
			}))
			defer server.Close()
			dir := t.TempDir()
			r := testRequest(t, requestConfig{URL: server.URL + "/a", Response: c.response})
			err := fetch(r, dir, 0)
			if c.message != "" {
				entries, _ := os.ReadDir(dir)
				if err == nil || !strings.Contains(err.Error(), c.message) || len(entries) != 0 {
					t.Errorf("err = %v, entries = %v", err, entries)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			content, err := os.ReadFile(filepath.Join(dir, r.fileName))
			if err != nil || (c.response == responseBody && string(content) != c.want) || !strings.Contains(string(content), c.want) {
				t.Errorf("content = %q, err = %v", content, err)
			}
		})
	}
}
