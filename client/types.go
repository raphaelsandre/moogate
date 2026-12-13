package main

type Credentials struct {
	WGProfile     string `json:"wgprofile"`
	SSHCredential string `json:"sshcredential"`
}
type OTA struct {
	WireGuard string
	SSH       string
}
type Session struct {
	Dir          string
	WGPath       string
	SSHKeyPath   string
	KnowHostPath string
}
