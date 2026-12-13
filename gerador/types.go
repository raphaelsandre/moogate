package main

type WireGuardCredentials struct {
	PrivateKey string
	PublicKey  string
	Address    string
	Profile    string
}

type SSHCredentials struct {
	PrivateKey string
	PublicKey  string
}

type Credentials struct {
	WireGuard WireGuardCredentials
	SSH       SSHCredentials
}

type OTA struct {
	WireGuard string
	SSH       string
}
