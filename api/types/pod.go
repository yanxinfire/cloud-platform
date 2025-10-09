package types

type Status struct {
	Ready string `json:"ready"`
}

type SinglePod struct {
	PodID    string `json:"podID"`
	Status   string `json:"status"`
	NodeName string `json:"nodeName"`
}

type Volume struct {
}
