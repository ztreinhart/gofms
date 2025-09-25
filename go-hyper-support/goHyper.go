package FedHyperSupport

const (
	FlowID          = "26614f2c-5aff-4fc0-ba72-f16d9c22703f"
	GlueID          = "b90edfae-397b-4a63-8729-0979f9b3196e"
	ConstantsID     = "e99f03d2-9b87-4f52-a380-63144c678469"
	RhoTID          = "2c59d5c4-b55e-4c45-a140-adae355b7e32"
	TimingID        = "f5e071f7-972e-4deb-8260-17c46d1d5086"
	RPMID           = "2f4deb5f-4f42-414c-bf13-3d15d2cba721"
	PipeSegParamsID = "795ce106-4b8f-4469-877d-4bf11f8e6114"
	PipeSegPrevID   = "e84c3b4a-c967-45a3-91b0-e262fbaa9149"
	PipeFitParamsID = "87c43386-ebf6-4cdf-9c01-4e48e102525a"
	PlenumPrevID    = "1b2ccdef-1c85-4f92-9249-a67bc3252638"
	CompTurbPrevID  = "021c419e-de08-4b0c-9257-443c5b22bfb7"
	HXPrevID        = "2a05ca31-6534-4c15-ab68-894e31c70de9"
	PostCombPrevID  = "c2e205c8-27fe-457e-ad38-54a1fd5f8713"
	QID             = "15f43fce-318f-4ed2-abd8-3c4230776e6e"
	CombPrevID      = "4b488cc4-141b-4c4f-97c5-25cfe8d34afc"
	CombParamsID    = "8854f09c-a3a6-4170-810b-d65e5564d284"
	AmbientID       = "04d29e62-fbb0-4ef6-9f82-0c2d1630cb5f"
	ElecLoadID      = "5d56aa3e-dfbe-4eb6-b441-d921f9064248"
	IOtagID         = "2fe09e76-bfee-4851-a6d3-603081671b4f"
	MathParamsID    = "b7da778c-5865-49f3-a666-1d9f91b7b9b5"
	ValveOpeningID  = "7efd41a1-b0f3-442d-806f-e69dfe2000d0"
	ValveDelPID     = "e2930bc9-f054-4f5b-9c39-067f70bef309"
	LooperID        = "04b56797-a2af-4ccf-aa4c-b3b35689b988"
	LoggerID		= "af49c689-88fa-4f3a-a551-48b2097d402b"
)

type Timing struct {
	Time0 float64 `json:"time0"`
	Time1 float64 `json:"time1"`
}
