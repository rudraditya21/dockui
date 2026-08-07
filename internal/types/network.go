package types

type Network struct {
	ID     string
	Name   string
	Driver string
	Scope  string
}

type NetworkDetails struct {
	ID         string
	Name       string
	Driver     string
	Scope      string
	CreatedAt  string
	Internal   bool
	Attachable bool
	Ingress    bool
	EnableIPv6 bool
	Labels     []string
	Options    []string
	Subnets    []string
	Gateways   []string
	Containers []string
	Peers      []string
}
