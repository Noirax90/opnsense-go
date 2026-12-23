package tailscale

// StatusPeers is the Peer field of the status: tailscaled keys it by node key,
// a shape the schema generator has no type for.
type StatusPeers map[string]StatusPeer
