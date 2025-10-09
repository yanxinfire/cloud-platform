package types

type IOTCluster struct {
	Key           string                `json:"key"`
	Name          string                `json:"name"`
	Description   string                `json:"description"`
	Status        int32                 `json:"status"`
	ConsoleUrl    string                `json:"console_url"`
	K8SRestConfig *K8SInfoForRestConfig `json:"k8s_rest_config"`
}

type K8SInfoForRestConfig struct {
	CertData      []byte `json:"cert_data"`
	KeyData       []byte `json:"key_data"`
	CAData        []byte `json:"ca_data"`
	Token         []byte `json:"token"`
	APIServerAddr string `json:"apiserver_addr"`
}
