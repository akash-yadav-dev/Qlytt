package protocol

import (
	"encoding/json"
	"time"

	"github.com/qlytt/qlytt/internal/domain"
)

const Version = 1

type Envelope struct {
	Type      string          `json:"type"`
	Version   int             `json:"version"`
	MessageID string          `json:"messageId"`
	Data      json.RawMessage `json:"data,omitempty"`
}

type Register struct {
	WorkerID    string   `json:"workerId"`
	Queue       string   `json:"queue"`
	Concurrency int      `json:"concurrency"`
	JobTypes    []string `json:"jobTypes,omitempty"`
}

type Capacity struct {
	Available int `json:"available"`
}

type Assignment struct {
	Job domain.Job `json:"job"`
}

type JobEvent struct {
	JobID      string          `json:"jobId"`
	Attempt    int             `json:"attempt"`
	LeaseToken string          `json:"leaseToken"`
	Result     json.RawMessage `json:"result,omitempty"`
	Error      string          `json:"error,omitempty"`
}

type LeaseRenew struct {
	Jobs []domain.LeaseRenewal `json:"jobs"`
}

type Ack struct {
	RefMessageID string `json:"refMessageId"`
}

type Cancel struct {
	JobID      string `json:"jobId"`
	Attempt    int    `json:"attempt"`
	LeaseToken string `json:"leaseToken"`
}

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Hello struct {
	ServerTime    time.Time `json:"serverTime"`
	LeaseDuration string    `json:"leaseDuration"`
}
