package token

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"time"
)

type Payload struct {
	Token     string    `json:"token"`
	Command   string    `json:"command"`
	EnvID     uint      `json:"env_id"`
	UserID    uint      `json:"user_id"`
	CreatedAt time.Time `json:"issued_at"`
}

type RequestToken struct {
	UID           uint   `json:"uid"`
	EnvID         uint   `json:"env_id"`
	Type          string `json:"type"`
	KubeConfig    string `json:"kube_config"`
	Namesapce     string `json:"namespace"`
	PodName       string `json:"pod_name"`
	ContainerName string `json:"container_name"`
	Lines         uint   `json:"lines"`
}

var payloads = map[string]Payload{}

func RandomString(length int) string {
	const base = 36
	size := big.NewInt(base)
	n := make([]byte, length)
	for i := range n {
		c, _ := rand.Int(rand.Reader, size)
		n[i] = strconv.FormatInt(c.Int64(), base)[0]
	}
	return string(n)
}

func Validate(input *RequestToken) error {
	if input.EnvID == 0 {
		return errors.New("envirnoment id required")
	} else if input.Type == "" {
		return errors.New("command type required")
	} else if input.PodName == "" {
		return errors.New("pod name is required")
	} else if input.Namesapce == "" {
		return errors.New("namespace not found")
	}
	return nil
}

func NewPayload(input *RequestToken) Payload {
	payload := Payload{
		UserID:    input.UID,
		EnvID:     input.EnvID,
		CreatedAt: time.Now(),
	}
	if input.Lines == 0 {
		input.Lines = 50
	}
	switch input.Type {
	case "logs":
		payload.Command = fmt.Sprintf("%s --kubeconfig %s -n %s %s -c %s -f --tail %d", input.Type, input.KubeConfig, input.Namesapce, input.PodName, input.ContainerName, input.Lines)
	case "exec":
		payload.Command = fmt.Sprintf("%s --kubeconfig %s -n %s %s -c %s -it -- sh", input.Type, input.KubeConfig, input.Namesapce, input.PodName, input.ContainerName)
	default:
		return Payload{}
	}
	payload.Token = RandomString(20)
	return payload
}

func GenerateToken(input *RequestToken) string {
	payload := NewPayload(input)
	payloads[payload.Token] = payload
	return payload.Token
}

func GetCommand(token string) Payload {
	p, ok := payloads[token]
	if ok {
		delete(payloads, token)
		return p
	}
	return Payload{}
}
