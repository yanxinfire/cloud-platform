package types

type CreateDeploymentRequest struct {
	Name        string            `json:"name"`
	Replicas    int32             `json:"replicas"`
	Image       string            `json:"image"`
	MaxCpu      int32             `json:"maxCpu"`
	MinCpu      int32             `json:"minCpu"`
	MaxMem      int32             `json:"maxMem"`
	MinMem      int32             `json:"minMem"`
	Commands    []string          `json:"commands"`
	Arguments   []string          `json:"arguments"`
	Enviroments map[string]string `json:"enviroments"`
	Ports       []int32           `json:"ports"`
	HostNetwork bool              `json:"hostNetwork"`
	//Volumes     []Volume      `json:"volumes"`
}

type UpdateDeploymentRequest = CreateDeploymentRequest

type SingleDeployment struct {
	Cluster      string            `json:"cluster"`
	Pods         []SinglePod       `json:"pods"`
	Nodes        []string          `json:"nodes"`
	Name         string            `json:"name"`
	Replicas     int32             `json:"replicas"`
	Image        string            `json:"image"`
	MaxCpu       int64             `json:"maxCpu"`
	MinCpu       int64             `json:"minCpu"`
	MaxMem       int64             `json:"maxMem"`
	MinMem       int64             `json:"minMem"`
	Commands     []string          `json:"commands"`
	Arguments    []string          `json:"arguments"`
	Environments map[string]string `json:"enviroments"`
	Ports        []int32           `json:"ports"`
	HostNetwork  bool              `json:"hostNetwork"`
	Status       Status            `json:"status"`
	//Volumes     []Volume      `json:"volumes"`
}
