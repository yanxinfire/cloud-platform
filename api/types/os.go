package types

type OS struct {
	Type OSType `json:"os"`
	//CPU architecture
	Arch OSArch `json:"arch"`
	//GPU settings
	GPUSettings GPUSettings `json:"gpuSettings"`
}

// GPU settings
type GPUSettings struct {
	//GPU count, must be whole number
	Count uint `json:"count" binding:"required"`
	//Brand
	Brand Brand `json:"brand" binding:"required"`
	//Accelerator name
	//This is the full name of the card
	//The name can only contain lowercase alphabets, digits and dashes
	Accelerator string `json:"accelerator"`
}
