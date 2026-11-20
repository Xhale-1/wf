package workflow

type Issue struct {
	ID          string
	Description string
}

type Decision struct {
	Description string `yaml:"desc"`
}

type Decisions map[string]Decision
