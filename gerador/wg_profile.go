package main

import "fmt"

func generateWGProfile(
	privateKey string,
) string {

	template := fmt.Sprintf(`
[Interface]
PrivateKey = %s
Address = %s/32

[Peer]
PublicKey = %s
Endpoint = %s
AllowedIPs = %s
PersistentKeepalive = %d
	`, privateKey, clientIP, serverPubKey, endpoint, allowedIPs, keepalive)
	return template
}
