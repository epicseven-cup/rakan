package types

import (
	"time"

	"github.com/google/uuid"
)

type Headers = map[string][]string

type HTTPMethod string

const (
	HTTPMethodGET     HTTPMethod = "GET"
	HTTPMethodPOST    HTTPMethod = "POST"
	HTTPMethodPUT     HTTPMethod = "PUT"
	HTTPMethodDELETE  HTTPMethod = "DELETE"
	HTTPMethodPATCH   HTTPMethod = "PATCH"
	HTTPMethodHEAD    HTTPMethod = "HEAD"
	HTTPMethodOPTIONS HTTPMethod = "OPTIONS"
	HTTPMethodTRACE   HTTPMethod = "TRACE"
)

type Request struct {
	ID           uuid.UUID
	Name         string
	Method       HTTPMethod
	URL          string
	Headers      Headers
	Body         string
	Variables    map[string]string
	CollectionID string
	FolderID     string
	CreatedAt    time.Time
}

func NewRequest() Request {
	return Request{
		ID:        uuid.New(),
		Method:    HTTPMethodGET,
		Headers:   make(Headers),
		Variables: make(map[string]string),
		CreatedAt: time.Now(),
	}
}

type Response struct {
	StatusCode int
	Status     string
	Headers    Headers
	Body       string
	Duration   time.Duration
	Size       uint
	Version    string
	Error      string
}

type HistoryEntry struct {
	Request   Request
	Response  Response
	Timestamp time.Time
}

type Folder struct {
	ID       uuid.UUID
	Name     string
	Requests []Request
}

type Collection struct {
	ID       uuid.UUID
	Name     string
	Folders  []Folder
	Requests []Request
}

type Environment struct {
	ID        uuid.UUID
	Name      string
	Variables map[string]string
}

type Config struct {
	ActiveEnvID uuid.UUID
	Version     string
}

type StartupOpts struct {
	URL            string
	Body           string
	Method         HTTPMethod
	EnvName        string
	CollectionName string
}
