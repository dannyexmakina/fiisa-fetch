package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	yaml "go.yaml.in/yaml/v4"
)

const stepFileName = "step"

const onErrorSkip = "skip"

const onErrorStop = "stop"

const responseBody = "body"

const responseHeader = "header"

type stepConfig struct {
	Name        any       `yaml:"name"`
	Description any       `yaml:"description"`
	Subcommand  any       `yaml:"subcommand"`
	Env         any       `yaml:"env"`
	Sources     any       `yaml:"sources"`
	Dir         any       `yaml:"dir"`
	Overwrite   any       `yaml:"overwrite"`
	Input       yaml.Node `yaml:"input"`
	Output      string    `yaml:"output"`
	Timeout     string    `yaml:"timeout"`
	OnError     string    `yaml:"onerror"`
	Response    string    `yaml:"response"`
}

type requestConfig struct {
	URL      string            `yaml:"url"`
	Method   string            `yaml:"method"`
	Params   map[string]string `yaml:"params"`
	Headers  map[string]string `yaml:"headers"`
	Cookies  map[string]string `yaml:"cookies"`
	Basic    *basicConfig      `yaml:"basic"`
	Cert     *certConfig       `yaml:"cert"`
	Response string            `yaml:"response"`
}

type basicConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

type certConfig struct {
	CertFile string `yaml:"certfile"`
	KeyFile  string `yaml:"keyfile"`
}

type step struct {
	requests []request
	output   string
	timeout  time.Duration
	skip     bool
}

type request struct {
	requestConfig
	url      *url.URL
	method   string
	fileName string
	response string
}

func loadStep(file string) (*step, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var config stepConfig
	if err := yaml.Load(content, &config, yaml.WithKnownFields()); err != nil {
		return nil, err
	}
	if config.Output == "" {
		return nil, errors.New(MessageOutputMissing)
	}
	s := &step{output: filepath.FromSlash(config.Output)}
	switch config.OnError {
	case "", onErrorStop:
	case onErrorSkip:
		s.skip = true
	default:
		return nil, fmt.Errorf("%w: %s", errors.New(MessageInvalidOnError), config.OnError)
	}
	if config.Timeout != "" {
		s.timeout, err = time.ParseDuration(config.Timeout)
		if err != nil || s.timeout <= 0 {
			return nil, fmt.Errorf("%w: %s", errors.New(MessageInvalidTimeout), config.Timeout)
		}
	}
	if config.Response == "" {
		config.Response = responseBody
	}
	if err := checkResponse(config.Response); err != nil {
		return nil, err
	}
	configs, err := loadInput(&config.Input)
	if err != nil {
		return nil, err
	}
	if len(configs) == 0 {
		return nil, errors.New(MessageInputEmpty)
	}
	seen := map[string]bool{}
	for _, c := range configs {
		r, err := newRequest(c, config.Response)
		if err != nil {
			return nil, err
		}
		if seen[r.fileName] {
			return nil, fmt.Errorf("%w: %s", errors.New(MessageDuplicateFileName), r.fileName)
		}
		seen[r.fileName] = true
		s.requests = append(s.requests, r)
	}
	return s, nil
}

func loadInput(input *yaml.Node) ([]requestConfig, error) {
	switch input.Kind {
	case 0:
		return nil, errors.New(MessageInputMissing)
	case yaml.ScalarNode:
		content, err := os.ReadFile(filepath.FromSlash(input.Value))
		if err != nil {
			return nil, err
		}
		configs, err := parseRequests(content)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", input.Value, err)
		}
		return configs, nil
	case yaml.SequenceNode:
		content, err := yaml.Marshal(input)
		if err != nil {
			return nil, err
		}
		return parseRequests(content)
	}
	return nil, errors.New(MessageInputInvalid)
}

func parseRequests(content []byte) ([]requestConfig, error) {
	if len(bytes.TrimSpace(content)) == 0 {
		return nil, errors.New(MessageInputEmpty)
	}
	var configs []requestConfig
	if err := yaml.Load(content, &configs, yaml.WithKnownFields()); err != nil {
		return nil, err
	}
	return configs, nil
}

func checkResponse(response string) error {
	if response != responseHeader && response != responseBody {
		return fmt.Errorf("%w: %s", errors.New(MessageInvalidResponse), response)
	}
	return nil
}

func newRequest(c requestConfig, defaultResponse string) (request, error) {
	r := request{requestConfig: c, response: defaultResponse}
	if c.Response != "" {
		if err := checkResponse(c.Response); err != nil {
			return r, err
		}
		r.response = c.Response
	}
	switch strings.ToUpper(c.Method) {
	case "", http.MethodGet:
		r.method = http.MethodGet
	case http.MethodPost:
		r.method = http.MethodPost
	default:
		return r, fmt.Errorf("%w: %s", errors.New(MessageInvalidMethod), c.Method)
	}
	u, err := url.Parse(c.URL)
	if err != nil {
		return r, err
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return r, fmt.Errorf("%w: %s", errors.New(MessageInvalidURL), u.Redacted())
	}
	r.url = u
	r.fileName = fileName(c.URL)
	return r, nil
}
