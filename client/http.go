package client

import (
	"io"
	"net/http"
	"strings"
	"time"

	types "github.com/epicseven-cup/rakan/model"
)

var httpClient = &http.Client{
	Timeout: 30 * time.Second,
}

func Interpolate(s string, envVars map[string]string, reqVars map[string]string) string {
	for k, v := range envVars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	for k, v := range reqVars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

func Execute(req types.Request, envVars map[string]string) types.Response {
	url := Interpolate(req.URL, envVars, req.Variables)

	body := Interpolate(req.Body, envVars, req.Variables)
	var bodyReader io.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	}

	httpReq, err := http.NewRequest(string(req.Method), url, bodyReader)
	if err != nil {
		return types.Response{Error: err.Error()}
	}

	for k, vals := range req.Headers {
		for _, v := range vals {
			httpReq.Header.Add(k, Interpolate(v, envVars, req.Variables))
		}
	}

	start := time.Now()
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return types.Response{Error: err.Error(), Duration: time.Since(start)}
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return types.Response{Error: err.Error(), Duration: time.Since(start)}
	}

	dur := time.Since(start)
	return types.Response{
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Headers:    types.Headers(resp.Header),
		Body:       string(respBody),
		Duration:   dur,
		Size:       uint(len(respBody)),
		Version:    resp.Proto,
	}
}
