package model

type Result struct {
	Input    string `json:"input"`
	Accepted bool   `json:"accepted"`
	Message  string `json:"message,omitempty"`
}
