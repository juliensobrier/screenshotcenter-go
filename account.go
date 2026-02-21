package screenshotcenter

import "encoding/json"

// AccountNamespace provides account-related API methods.
type AccountNamespace struct {
	client *Client
}

// Info returns the current account details (balance, plan, etc.).
func (a *AccountNamespace) Info() (*Account, error) {
	raw, err := a.client.get("/account/info", nil)
	if err != nil {
		return nil, err
	}
	var acc Account
	return &acc, json.Unmarshal(raw, &acc)
}
