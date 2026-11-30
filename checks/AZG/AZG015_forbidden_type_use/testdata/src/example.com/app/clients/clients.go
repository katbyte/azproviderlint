package clients

// the package that declares the type may use it
type Client struct {
	Account *Account
	Compute *Compute
}

type Account struct{ SubscriptionId string }

type Compute struct{ Name string }

func (c *Client) Stop() {}

func New() *Client { return &Client{} }

type Other struct{}
