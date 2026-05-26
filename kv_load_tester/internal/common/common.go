package common

const ServerURL = "http://localhost:8080"

const (
	GET    = 1
	POST   = 2
	DELETE = 3
	UPDATE = 4
)

type Request_payload struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Response_payload struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Source string `json:"source"`
}
