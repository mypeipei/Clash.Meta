package outbound

type TailscalePeerSnapshot struct {
	HostName     string   `json:"hostName"`
	DNSName      string   `json:"dnsName"`
	TailscaleIPs []string `json:"tailscaleIps"`
	Online       bool     `json:"online"`
	Active       bool     `json:"active"`
	CurAddr      string   `json:"curAddr"`
	Relay        string   `json:"relay"`
}

type TailscaleStatusSnapshot struct {
	Started      bool                    `json:"started"`
	BackendState string                  `json:"backendState"`
	AuthURL      string                  `json:"authUrl"`
	StateDir     string                  `json:"stateDir"`
	SelfIPs      []string                `json:"selfIps"`
	Health       []string                `json:"health"`
	Peers        []TailscalePeerSnapshot `json:"peers"`
}

type TailscalePingSnapshot struct {
	IP             string  `json:"ip"`
	Endpoint       string  `json:"endpoint"`
	DERPRegionID   int     `json:"derpRegionId"`
	DERPRegionCode string  `json:"derpRegionCode"`
	LatencyMs      float64 `json:"latencyMs"`
	Err            string  `json:"err"`
}
