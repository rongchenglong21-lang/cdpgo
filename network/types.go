package network

// RequestInfo contains captured request details.
type RequestInfo struct {
	RequestID string
	URL       string
	Method    string
	Headers   map[string]string
	Body      string
}

// ResponseInfo contains captured response details.
type ResponseInfo struct {
	RequestID string
	URL       string
	Status    int
	Headers   map[string]string
	Body      []byte
	MIMEType  string
}

// Intercepted represents a matched request-response pair.
type Intercepted struct {
	Request  RequestInfo
	Response ResponseInfo
}
