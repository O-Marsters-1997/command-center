package derive

type StepStats struct {
	Workflow    string
	Revision    int
	Step        string
	Runs        int
	PassRate    float64
	MeanRounds  float64
	MeanSeconds float64
	Spend       float64
	ParkRate    float64
}
