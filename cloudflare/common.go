// Package cloudflare contains logic specific
// to the cloudflare APIs
package cloudflare

import (
	"github.com/cloudflare/cloudflare-go/v5"
	"github.com/cloudflare/cloudflare-go/v5/option"
	"github.com/steventhorne/cfgo/util"
)

func getClient() (*cloudflare.Client, error) {
	token, err := util.GetCredentials()
	if err != nil {
		return nil, err
	}

	return cloudflare.NewClient(
		option.WithAPIToken(token),
	), nil
}
