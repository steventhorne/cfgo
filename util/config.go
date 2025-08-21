// Package util contains utility functions and
// types that are used commonly throughout the
// project
package util

import (
	"fmt"

	"github.com/99designs/keyring"
)

const (
	serviceName = "cfgo"
	apiTokenKey = "cloudflare_token"
)

func GetCredentials() (apiToken string, err error) {
	kr, err := keyring.Open(keyring.Config{
		ServiceName: "cfgo",
	})
	if err != nil {
		return "", fmt.Errorf("failed to open keyring: %w", err)
	}

	apiKeyItem, err := kr.Get(apiTokenKey)
	if err != nil || len(apiKeyItem.Data) <= 0 {
		return "", fmt.Errorf("cloudflare token not yet configured\nplease use `%s config` to configure this command", serviceName)
	}

	apiToken = string(apiKeyItem.Data)
	return
}

func SetCredentials(apiToken string) error {
	kr, err := keyring.Open(keyring.Config{
		ServiceName: "cfgo",
	})
	if err != nil {
		return fmt.Errorf("failed to open keyring: %w", err)
	}

	err = kr.Set(keyring.Item{
		Key:  apiTokenKey,
		Data: []byte(apiToken),
	})
	if err != nil {
		return err
	}

	return nil
}
